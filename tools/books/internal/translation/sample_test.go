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

// TestBlindQueue lets a waiting reviewer act on a finding while the reader continues.
func TestBlindQueue(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	next := o
	next.Entry, next.Accept = "0038", true
	turn(t, next, "prepare")
	put(t, "out/test/0038/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	turn(t, next, "validate")
	approve(t, next, next.Entry)
	o.Limit = 2
	flag := o
	flag.Request = sampleToken(t, turn(t, o, "sample"))
	flag.Findings = []string{"1=Check the color"}
	review := o
	review.Entry, review.Next, review.Wait = "", true, 3*time.Second
	synctest.Test(t, func(t *testing.T) {
		done := make(chan error, 1)
		var result strings.Builder
		go func() {
			time.Sleep(time.Second / 2)
			done <- Run(t.Context(), &result, "sample", flag)
		}()
		task := turn(t, review, "review")
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if out := result.String(); !strings.Contains(out, "Entry: 0038") || strings.Contains(out, "Check the color") {
			t.Fatal(out)
		}
		if !strings.Contains(task, "Objection: "+flag.Request) || !strings.Contains(task, "1=Check the color") {
			t.Fatal(task)
		}
		if !strings.Contains(task, "[1] 顏色 red。") || !strings.Contains(task, "Color gold.") || strings.Contains(task, "Color blue.") {
			t.Fatalf("expected just the flagged pair and its neighbor: %s", task)
		}
		run(t, o, "status", "Pending blind objections: 0037", false)
		run(t, o, "stats", "blind_to_reviewer=unavailable", false)
		check := o
		check.Checked = flag.Request
		run(t, check, "sample", "pending", true)
		time.Sleep(2 * time.Second)
		flag.Reopen = true
		run(t, flag, "review", "Requested corrections", false)
		run(t, check, "sample", "stale", true)
		run(t, o, "stats", "blind_to_reviewer=2.5s", false)
	})
}

// TestBlindDecisions binds objections to inspected samples and leaves confirmation with the reader.
func TestBlindDecisions(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	original := approve(t, o, o.Entry)
	token := sampleToken(t, turn(t, o, "sample"))
	flag := o
	flag.Request, flag.Findings = token, []string{"13=Beyond the last paragraph"}
	run(t, flag, "sample", "block", true)
	view := turn(t, o, "sample")
	for _, block := range strings.Fields("2 3 4 5 6 7 8 9 10 11") {
		if !strings.Contains(view, "["+block+"] ") {
			flag.Findings = []string{block + "=Unseen paragraph"}
			run(t, flag, "sample", "outside the sample", true)
			break
		}
	}
	flag.Findings = []string{"0=Check the title"}
	flag.Checked = token
	run(t, flag, "sample", "flag", true)
	flag.Checked = ""
	run(t, flag, "sample", "No work", false)
	run(t, o, "review", "0=Check the title", false)
	batch := o
	batch.Entry, batch.Batch, batch.Accept = "", true, true
	run(t, batch, "validate", "Checked: 1", false)
	release := o
	release.Writer = "./missing"
	run(t, release, "publish", "pending blind", true)
	reapprove := o
	reapprove.Approve, reapprove.FullRead = original, true
	run(t, reapprove, "review", "pending blind", true)
	dismiss := o
	dismiss.Dismiss = token + "bad"
	run(t, dismiss, "review", "stale", true)
	dismiss.Dismiss = token
	run(t, dismiss, "review", "Dismissed", false)
	run(t, dismiss, "review", "stale", true)
	run(t, o, "sample", "Sample: "+token, false)
	release.RequireSamples = true
	run(t, release, "publish", "blind check", true)
	check := o
	check.Checked = token
	run(t, check, "sample", "Samples checked: 1/1", false)
	run(t, flag, "sample", "checked", true)
	run(t, reapprove, "review", "Approved", false)
	run(t, flag, "sample", "stale", true)
	run(t, release, "publish", "blind check", true)
}

// TestObjectionIntegrity rejects stale decisions and damaged reports without losing publication protection.
func TestObjectionIntegrity(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	original := approve(t, o, o.Entry)
	flag := o
	flag.Request = sampleToken(t, turn(t, o, "sample"))
	flag.Findings = []string{"1=Inspect the color"}
	run(t, flag, "sample", "Flagged", false)
	request := flag
	request.Reopen, request.Request = true, original
	run(t, request, "review", "stale objection", true)
	run(t, o, "review", "Objection: "+flag.Request, false)
	const pending = "out/test/0037/entry.pending"
	validation := groupFile(t, pending)
	put(t, pending, "stale")
	request.Request = flag.Request
	run(t, request, "review", "missing validation", true)
	dismiss := o
	dismiss.Dismiss = flag.Request
	run(t, dismiss, "review", "missing validation", true)
	put(t, pending, validation)
	run(t, o, "review", "Objection: "+flag.Request, false)
	files, err := filepath.Glob("out/test/0037/samples/*.json")
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	put(t, files[0], "{}")
	run(t, o, "review", "invalid blind objection", true)
	batch := o
	batch.Entry, batch.Batch, batch.Accept = "", true, true
	run(t, batch, "validate", "Checked: 1", false)
	o.Writer = "./missing"
	run(t, o, "publish", "invalid blind objection", true)
}
