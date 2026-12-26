package translation

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// sampleDraft validates twelve aligned paragraphs without granting approval.
func sampleDraft(t *testing.T, id, kind string) Options {
	t.Helper()
	o := fixture(t)
	var source, target []string
	for _, name := range strings.Split("red gold blue violet silver white black green pink orange grey brown", " ") {
		source = append(source, "顏色 "+name+"。")
		target = append(target, "Color "+name+".")
	}
	replaceSource(t, id, "---\ntitle: 色\nsource: https://example.org/colors\nkind: "+kind+"\n---\n\n"+strings.Join(source, "\n\n"))
	o.Entry, o.Limit = id, 1
	run(t, o, "prepare", id, false)
	put(t, "out/test/"+id+"/en.md", "# Colors\n\n"+strings.Join(target, "\n\n"))
	o.Accept = true
	run(t, o, "validate", id, false)
	o.Accept = false
	return o
}

// sampleToken returns the opaque confirmation for the displayed passage.
func sampleToken(t *testing.T, out string) string {
	t.Helper()
	_, key, ok := strings.Cut(out, "Sample: ")
	if !ok {
		t.Fatal(out)
	}
	return strings.TrimSpace(key)
}

// TestBlindSample verifies scope, immediate availability and isolated, repeatable selection.
func TestBlindSample(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	o.Limit = 2
	run(t, o, "sample", "No work", false)
	approve(t, o, o.Entry)
	put(t, "out/test/0037/brief.md", "confidential")
	put(t, "out/test/0037/notes.md", "confidential")
	out := turn(t, o, "sample")
	indices := regexp.MustCompile(`(?m)^\[([0-9]+)\]`).FindAllString(out, -1)
	if len(indices) != 6 || indices[0] != "[1]" || indices[5] != "[12]" || len(slices.Compact(indices)) != 6 ||
		!strings.Contains(out, "顏色 red。") || !strings.Contains(out, "Color brown.") ||
		strings.Contains(out, "confidential") || strings.Contains(out, "Approved") || strings.Contains(out, "Entry: 0038") {
		t.Fatal(out)
	}
	if again := turn(t, o, "sample"); again != out {
		t.Fatal("sampling changed before confirmation")
	}
	o.Checked = sampleToken(t, out)
	wrong := o
	wrong.Entry, wrong.Limit = "0038", 1
	run(t, wrong, "sample", "sample", true)
	run(t, o, "sample", "No work", false)
	o.Checked, o.Limit = "", 1
	run(t, o, "sample", "Samples checked: 1/1", false)
	files, err := filepath.Glob("out/test/0037/samples/*.md")
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	put(t, files[0], "damaged")
	run(t, o, "sample", "Samples checked: 1/1", false)
	if groupFile(t, files[0]) != out {
		t.Fatal("lost the original checked sample")
	}
	o.Limit = 4
	run(t, o, "sample", "only 3", true)
}

// TestSampleReadAhead skips a withdrawn approval and includes complete legacy author notes.
func TestSampleReadAhead(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	key := approve(t, o, o.Entry)
	o.Limit = 2
	first := turn(t, o, "sample")
	request := o
	request.Reopen, request.Request = true, key
	request.Findings = []string{"1=Change the spelling"}
	run(t, request, "review", "Requested corrections", false)
	const original = "# 作者的話\n\n一。\n\n二。\n\n三。\n\n四。\n\n五。\n\n六。\n\n七。"
	replaceSource(t, "0038", original)
	next := o
	next.Entry, next.Accept = "0038", true
	turn(t, next, "prepare")
	put(t, "out/test/0038/en.md", "# Author's Note\n\nOne.\n\nTwo.\n\nThree.\n\nFour.\n\nFive.\n\nSix.\n\nSeven.")
	turn(t, next, "validate")
	approve(t, next, next.Entry)
	got := turn(t, o, "sample")
	if !strings.Contains(got, "Entry: 0038") || strings.Count(got, "\n[") != 7 {
		t.Fatal(got)
	}
	o.Checked = sampleToken(t, got)
	run(t, o, "sample", "No work", false)
	o.Checked = sampleToken(t, first)
	run(t, o, "sample", "stale", true)
}

// TestSampleRevision retains the initial excerpt, rejects stale confirmation and checks the new pair.
func TestSampleRevision(t *testing.T) {
	o := sampleDraft(t, "0037", "author-note")
	key := approve(t, o, o.Entry)
	out := turn(t, o, "sample")
	if strings.Count(out, "Color ") != 12 {
		t.Fatalf("shortened author note: %s", out)
	}
	check := o
	check.Checked = sampleToken(t, out)
	run(t, check, "sample", "Samples checked: 1/1", false)
	request := o
	request.Reopen, request.Request = true, key
	request.Findings = []string{"1=Change the spelling"}
	run(t, request, "review", "Requested corrections", false)
	run(t, check, "sample", "stale", true)
	run(t, o, "sample", "No work", false)
	draft := "out/test/0037/en.md"
	put(t, draft, strings.Replace(groupFile(t, draft), "Color red.", "Colour red.", 1))
	o.Accept = true
	run(t, o, "validate", "0037", false)
	run(t, o, "sample", "No work", false)
	approve(t, o, o.Entry)
	run(t, check, "sample", "stale", true)
	revised := turn(t, o, "sample")
	if !strings.Contains(revised, "Colour red.") || sampleToken(t, revised) == check.Checked {
		t.Fatal(revised)
	}
	files, err := filepath.Glob("out/test/0037/samples/*.md")
	if err != nil || len(files) != 2 || !strings.Contains(groupFile(t, files[0])+groupFile(t, files[1]), "Color red.") {
		t.Fatalf("lost initial sample: %v %v", files, err)
	}
	check.Checked = sampleToken(t, revised)
	put(t, draft, "tampered")
	run(t, check, "sample", "stale", true)
}

// TestSampleWait wakes on the next approval and never treats a timeout as a complete batch.
func TestSampleWait(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	path := "out/test/0037/bilingual.review"
	receipt := groupFile(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	o.Wait = 3 * time.Second
	synctest.Test(t, func(t *testing.T) {
		run(t, o, "sample", "deadline exceeded", true)
		written := make(chan error, 1)
		go func() {
			time.Sleep(time.Second / 2)
			written <- os.WriteFile(path, []byte(receipt), 0o600)
		}()
		out := turn(t, o, "sample")
		if err := <-written; err != nil || !strings.Contains(out, "Sample: 0037:") {
			t.Fatalf("missed approval: %s %v", out, err)
		}
	})
}
