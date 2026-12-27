package translation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// TestBoundedWorkers waits for the last sample without consuming later drafts.
func TestBoundedWorkers(t *testing.T) {
	queue := reviewQueue(t, "0037", "0038")
	queue.ThroughEntry = "0037"
	translator := queue
	translator.Next, translator.Role = false, "translator"
	run(t, translator, "next", "No work", false)
	decision := queue
	decision.Entry, decision.Checkpoint = "0037", lastThrough(t, turn(t, queue, "review"))
	decision.Approve, decision.Checkpoint = decisionToken(t, turn(t, decision, "review")), ""
	run(t, decision, "review", "No work", false)
	sample := queue
	sample.ThroughEntry, sample.Next, sample.Entry, sample.Limit = "", false, "0037", 1
	sample.Checked = sampleToken(t, turn(t, sample, "sample"))
	synctest.Test(t, func(t *testing.T) {
		queue.Wait, translator.Wait = 3*time.Second, 3*time.Second
		run(t, queue, "review", "No work", false)
		done := make(chan error, 1)
		go func() {
			time.Sleep(time.Second / 2)
			var out strings.Builder
			done <- Run(t.Context(), &out, "sample", sample)
		}()
		run(t, translator, "next", "Batch complete through 0037", false)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		run(t, queue, "review", "Batch complete through 0037", false)
	})
	queue.Wait, queue.ThroughEntry = 0, ""
	run(t, queue, "review", "Entry: 0038", false)
}

// TestBoundedReceipts requires current evidence for every earlier entry too.
func TestBoundedReceipts(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	o.Checked = sampleToken(t, turn(t, o, "sample"))
	run(t, o, "sample", "Samples checked: 1/1", false)
	o.Checked, o.Entry, o.Accept = "", "0038", true
	turn(t, o, "prepare")
	put(t, "out/test/0038/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Checked = sampleToken(t, turn(t, o, "sample"))
	run(t, o, "sample", "Samples checked: 1/1", false)
	worker := o
	worker.Checked, worker.Entry, worker.Accept = "", "", false
	worker.Role, worker.ThroughEntry = "translator", "0038"
	run(t, worker, "next", "Batch complete through 0038", false)
	const first = "out/test/0037/"
	packet := first + sampleFile(groupFile(t, first+"sample.checked"))
	original := groupFile(t, packet)
	put(t, packet, "damaged")
	run(t, worker, "next", "No work", false)
	put(t, packet, original)
	const pending = "out/test/0037/entry.pending"
	receipt := groupFile(t, pending)
	put(t, pending, receipt+"Check the glossary")
	run(t, worker, "next", "No work", false)
	put(t, pending, receipt)
	const approval = "out/test/0037/bilingual.review"
	if err := os.Chtimes(approval, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	run(t, worker, "next", "No work", false)
	o.Checked, o.Entry = "", "0037"
	o.Request = sampleToken(t, turn(t, o, "sample"))
	o.Findings = []string{"1=Check the color"}
	run(t, o, "sample", "Flagged", false)
	worker.Next, worker.Role = true, ""
	run(t, worker, "review", "Objection: "+o.Request, false)
}

// TestBoundedRange respects a published prefix and excludes later staged entries.
func TestBoundedRange(t *testing.T) {
	o := fixture(t)
	const manifest = "books/story/files.json"
	original := groupFile(t, manifest)
	const previous = "# Previous\n\nThe end."
	pinned := strings.Replace(original, `"integrity":{`, `"integrity":{"0037/en.md":"`+digest([]byte(previous))+`",`, 1)
	put(t, manifest, pinned)
	put(t, "bazel-bin/books/story/0037/en.md", previous)
	for _, id := range []string{"0038", "0065"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
	}
	o.Entry, o.Role, o.ThroughEntry = "", "translator", "0037"
	run(t, o, "next", "--through-entry", true)
	o.ThroughEntry = "0038"
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = strings.NewReader("# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "advance", "No work", false)
	unbounded := o
	unbounded.ThroughEntry = ""
	o.At = cursor(t, turn(t, unbounded, "next"))
	o.Chunk = strings.NewReader("# Note\n\nThank you.")
	run(t, o, "advance", "entry", true)
	if _, err := os.Stat("out/test/0065/en.md"); !os.IsNotExist(err) {
		t.Fatal("later entry was changed", err)
	}
	put(t, manifest, strings.Replace(pinned, "0037/en.md", "0038/en.md", 1))
	o.ThroughEntry = "0065"
	run(t, o, "next", "--through-entry", true)
}

// TestBoundedAdvance rejects mixed corrections atomically and stops after the last edit.
func TestBoundedAdvance(t *testing.T) {
	reader := reviewQueue(t, "0037", "0038")
	first := lastThrough(t, turn(t, reader, "review"))
	reader.Entry, reader.Checkpoint, reader.Findings = "0037", first, []string{"1=Restore name"}
	reader.Checkpoint = lastThrough(t, turn(t, reader, "review"))
	reader.Entry, reader.ThroughEntry = "0038", "0037"
	run(t, reader, "review", "--through-entry", true)
	reader.ThroughEntry = ""
	run(t, reader, "review", "Requested corrections", false)
	writer := reader
	writer.Next, writer.Role, writer.Entry, writer.Checkpoint, writer.Findings = false, "translator", "", "", nil
	corrections := turn(t, writer, "next")
	writer.ThroughEntry = "0037"
	writer.Fixes = []string{
		replacement(t, corrections, "0037:1", "Little Yuan ran."),
		replacement(t, corrections, "0038:1", "Little Yuan sprinted."),
	}
	run(t, writer, "advance", "entry", true)
	if !strings.Contains(groupFile(t, "out/test/0037/en.md"), "The boy ran.") {
		t.Fatal("applied part of a rejected correction")
	}
	writer.Fixes = writer.Fixes[:1]
	run(t, writer, "advance", "No work", false)
}

// TestBoundedWait keeps external cancellation and pin changes distinct from an idle timeout.
func TestBoundedWait(t *testing.T) {
	o := fixture(t)
	o.Role, o.Wait, o.ThroughEntry = "translator", 3*time.Second, "bad"
	run(t, o, "next", "--through-entry", true)
	o.ThroughEntry = "0037"
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		var out strings.Builder
		if err := Run(ctx, &out, "next", o); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("caller timeout returned %q, %v", out.String(), err)
		}
		pins := groupFile(t, "books/story/files.json")
		done := make(chan error, 1)
		go func() {
			time.Sleep(time.Second / 2)
			done <- os.WriteFile("books/story/files.json", []byte(pins+"\n"), 0o600)
		}()
		run(t, o, "next", "pins changed", true)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}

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
	packet := groupFile(t, files[0])
	put(t, files[0], "damaged")
	run(t, o, "sample", "Samples checked: 1/1", false)
	if groupFile(t, files[0]) != packet {
		t.Fatal("lost the original checked sample")
	}
	o.Limit = 4
	run(t, o, "sample", "only 3", true)
}

// TestBlindSourceContext keeps repairs visible without extending the retained sample.
func TestBlindSourceContext(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	o.Input = "repair.md"
	put(t, o.Input, strings.ReplaceAll(groupFile(t, "out/test/0037/source.md"), "顏色", "色彩"))
	turn(t, o, "prepare")
	o.Input, o.Accept = "", true
	turn(t, o, "validate")
	o.Accept = false
	approve(t, o, o.Entry)
	out := turn(t, o, "sample")
	const passages = `Entry: 0037
zh-Hant: 色
en: Colors
[1] 色彩 red。
    Color red.
[2] 色彩 gold。
    Color gold.
Source 3: 色彩 blue。
Source 6: 色彩 white。
[7] 色彩 black。
    Color black.
Source 8: 色彩 green。
[9] 色彩 pink。
    Color pink.
[10] 色彩 orange。
    Color orange.
Source 11: 色彩 grey。
[12] 色彩 brown。
    Color brown.
`
	token := sampleToken(t, out)
	if out != passages+"Sample: "+token+"\n" {
		t.Fatal(out)
	}
	path := "out/test/0037/" + sampleFile(token)
	packet := groupFile(t, path)
	if packet != regexp.MustCompile(`(?m)^Source [0-9]+: .*\n`).ReplaceAllString(out, "") {
		t.Fatalf("changed retained sample: %s", packet)
	}
	flag := o
	flag.Request, flag.Findings = token, []string{"8=Check the context"}
	run(t, flag, "sample", "outside the sample", true)
	o.Checked = token
	put(t, path, out)
	run(t, o, "sample", "missing or changed sample", true)
	put(t, path, packet)
	run(t, o, "sample", "Samples checked: 1/1", false)
}

// TestBlindRepeat compares source and target edits, including a change in the benchmark itself.
func TestBlindRepeat(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	first := turn(t, o, "sample")
	o.Checked = sampleToken(t, first)
	run(t, o, "sample", "Samples checked: 1/1", false)
	const dir = "out/test/0037/"
	old := dir + sampleFile(o.Checked)
	packet := groupFile(t, old)
	o.Checked = ""
	o.Input = "repair.md"
	put(t, o.Input, strings.Replace(groupFile(t, dir+"source.md"), "顏色 green。", "色彩 green。", 1))
	turn(t, o, "prepare")
	o.Input, o.Accept = "", true
	draft := strings.NewReplacer("Color red.", "Colour red.", "Color violet.", "Colour violet.")
	put(t, dir+"en.md", draft.Replace(groupFile(t, dir+"en.md")))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	put(t, dir+"notes.md", "confidential")
	out := turn(t, o, "sample")
	if !strings.Contains(out, "Benchmark pairs: 6\nAdditional pairs: 2\n") ||
		strings.Count(out, "\n[") != 8 || strings.Contains(out, "confidential") ||
		!strings.Contains(out, "[1] 顏色 red。\n    Colour red.") ||
		!strings.Contains(out, "Source 3: 顏色 blue。\n[4] 顏色 violet。\n    Colour violet.\nSource 5: 顏色 silver。") ||
		!strings.Contains(out, "[8] 色彩 green。\n    Color green.") || strings.Contains(out, "Color silver.") {
		t.Fatal(out)
	}
	if turn(t, o, "sample") != out || groupFile(t, old) != packet {
		t.Fatal("resuming changed a retained packet")
	}
	key := sampleToken(t, out)
	flag := o
	flag.Request, flag.Findings = key, []string{"5=Source context only"}
	run(t, flag, "sample", "outside the sample", true)
	flag.Findings = []string{"4=Inspect the spelling", "8=Inspect the repair"}
	run(t, flag, "sample", "Flagged", false)
	run(t, o, "review", "4=Inspect the spelling", false)
	dismiss := o
	dismiss.Dismiss = key
	run(t, dismiss, "review", "Dismissed", false)
	if again := turn(t, o, "sample"); again != out {
		t.Fatal(again)
	}
	o.Checked = key
	run(t, o, "sample", "Samples checked: 1/1", false)
	o.Checked = ""
	approve(t, o, o.Entry)
	again := turn(t, o, "sample")
	if sampleToken(t, again) == key || strings.Count(again, "\n[") != 6 || strings.Contains(again, "Colour violet.") {
		t.Fatal(again)
	}
}

// TestBlindRepeatInterrupted keeps unconfirmed edits visible across multiple approvals.
func TestBlindRepeatInterrupted(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	turn(t, o, "sample")
	const draft = "out/test/0037/en.md"
	o.Accept = true
	put(t, draft, strings.Replace(groupFile(t, draft), "Color violet.", "Colour violet.", 1))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	stale := o
	stale.Checked = sampleToken(t, turn(t, o, "sample"))
	put(t, draft, strings.Replace(groupFile(t, draft), "Color grey.", "Colour grey.", 1))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	run(t, stale, "sample", "stale", true)
	out := turn(t, o, "sample")
	if !strings.Contains(out, "Additional pairs: 2") || !strings.Contains(out, "Colour violet.") ||
		!strings.Contains(out, "Colour grey.") {
		t.Fatal(out)
	}
	o.Checked = sampleToken(t, out)
	run(t, o, "sample", "Samples checked: 1/1", false)
	o.Checked = ""
	put(t, draft, strings.Replace(groupFile(t, draft), "Color green.", "Colour green.", 1))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	out = turn(t, o, "sample")
	if !strings.Contains(out, "Additional pairs: 1") || !strings.Contains(out, "Colour green.") ||
		strings.Contains(out, "Colour violet.") || strings.Contains(out, "Colour grey.") {
		t.Fatal(out)
	}
}

// TestBlindChangingBenchmark retains both pending and new edits during an unchecked note.
func TestBlindChangingBenchmark(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	o.Checked = sampleToken(t, turn(t, o, "sample"))
	run(t, o, "sample", "Samples checked: 1/1", false)
	o.Checked, o.Accept = "", true
	const dir = "out/test/0037/"
	original := groupFile(t, dir+"source.md")
	put(t, dir+"en.md", strings.Replace(groupFile(t, dir+"en.md"), "Color violet.", "Colour violet.", 1))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	run(t, o, "sample", "Additional pairs: 1", false)
	o.Input = "repair.md"
	put(t, o.Input, strings.Replace(original, "kind: chapter", "kind: author-note", 1))
	turn(t, o, "prepare")
	o.Input = ""
	put(t, dir+"en.md", strings.Replace(groupFile(t, dir+"en.md"), "Color green.", "Colour green.", 1))
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	note := turn(t, o, "sample")
	if strings.Count(note, "\n[") != 12 || strings.Contains(note, "Additional pairs") {
		t.Fatal(note)
	}
	o.Input = "repair.md"
	put(t, o.Input, original)
	turn(t, o, "prepare")
	o.Input = ""
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	out := turn(t, o, "sample")
	if !strings.Contains(out, "Additional pairs: 2") || !strings.Contains(out, "Colour violet.") ||
		!strings.Contains(out, "Colour green.") {
		t.Fatal(out)
	}
	o.Checked = sampleToken(t, out)
	run(t, o, "sample", "Samples checked: 1/1", false)
	o.Checked = ""
	approve(t, o, o.Entry)
	if again := turn(t, o, "sample"); strings.Count(again, "\n[") != 6 {
		t.Fatal(again)
	}
}

// TestBlindRepeatLegacy requires an explicit full recheck when earlier paragraphs are unknown.
func TestBlindRepeatLegacy(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	const dir = "out/test/0037/"
	key := "0037:" + strings.Repeat("a", 64)
	put(t, dir+"sample.checked", key)
	put(t, dir+sampleFile(key), "Earlier excerpt\nSample: "+key+"\n")
	out := turn(t, o, "sample")
	if strings.Count(out, "\n[") != 12 || !strings.Contains(out, "Benchmark pairs: 6\nAdditional pairs: 6\n") {
		t.Fatal(out)
	}
	o.Checked = sampleToken(t, out)
	run(t, o, "sample", "Samples checked: 1/1", false)
	batch := o
	batch.Checked, batch.Entry, batch.Batch, batch.Accept = "", "", true, true
	run(t, batch, "validate", "Checked: 1", false)
	release := o
	release.Checked, release.RequireSamples, release.Writer = "", true, "./missing"
	packet := dir + sampleFile(groupFile(t, dir+"sample.checked"))
	put(t, packet, "damaged")
	run(t, release, "publish", "blind check", true)
	run(t, release, "sample", "Samples checked: 1/1", false)
	if strings.Count(groupFile(t, packet), "\n[") != 12 {
		t.Fatal("lost additional pairs during recovery")
	}
}

// TestLegacyPublishedSample preserves a verified prefix without weakening active releases.
func TestLegacyPublishedSample(t *testing.T) {
	o := sampleDraft(t, "0037", "chapter")
	approve(t, o, o.Entry)
	o.Checked = sampleToken(t, turn(t, o, "sample"))
	run(t, o, "sample", "Samples checked: 1/1", false)
	const dir = "out/test/0037/"
	packet := dir + sampleFile(o.Checked)
	put(t, dir+sampleFile("0037:"+strings.Repeat("a", 64)), "Older packet")
	if err := os.Remove(dir + "sample.blocks"); err != nil {
		t.Fatal(err)
	}
	o.Checked = ""
	batch := o
	batch.Entry, batch.Batch, batch.Accept = "", true, true
	run(t, batch, "validate", "Checked: 1", false)
	o.RequireSamples, o.Writer = true, "./missing"
	run(t, o, "publish", "blind check", true)
	replacePinned(t, "0037/en.md", groupFile(t, dir+"ready.md"))
	run(t, o, "sample", "Samples checked: 1/1", false)
	run(t, o, "publish", "Uploaded: 0", false)
	put(t, packet, "damaged")
	run(t, o, "publish", "blind check", true)
}

// TestBlindRecoverCoverage preserves older checks and never drops a previously added pair.
func TestBlindRecoverCoverage(t *testing.T) {
	for _, failure := range []string{"missing", "damaged"} {
		t.Run(failure, func(t *testing.T) {
			o := sampleDraft(t, "0037", "chapter")
			approve(t, o, o.Entry)
			o.Checked = sampleToken(t, turn(t, o, "sample"))
			run(t, o, "sample", "Samples checked: 1/1", false)
			const dir = "out/test/0037/"
			// A legacy confirmation with its exact original packet is valid.
			if err := os.Remove(dir + "sample.blocks"); err != nil {
				t.Fatal(err)
			}
			o.Checked = ""
			run(t, o, "sample", "Samples checked: 1/1", false)
			o.Accept = true
			put(t, dir+"en.md", strings.Replace(groupFile(t, dir+"en.md"), "Color violet.", "Colour violet.", 1))
			turn(t, o, "validate")
			approve(t, o, o.Entry)
			revised := turn(t, o, "sample")
			if !strings.Contains(revised, "Additional pairs: 1") {
				t.Fatal(revised)
			}
			o.Checked = sampleToken(t, revised)
			run(t, o, "sample", "Samples checked: 1/1", false)
			if failure == "damaged" {
				put(t, dir+"sample.blocks", "invalid coverage")
			} else if err := os.Remove(dir + "sample.blocks"); err != nil {
				t.Fatal(err)
			}
			run(t, o, "sample", "stale", true)
			o.Checked = ""
			t.Run("publication in progress", func(t *testing.T) {
				lock, err := lockBook(o.Book)
				if err != nil {
					t.Fatal(err)
				}
				defer lock.Close()
				run(t, o, "sample", "lock book", true)
				if got := groupFile(t, dir+"sample.checked"); got != sampleToken(t, revised) {
					t.Fatal("changed the confirmation during publication")
				}
			})
			recovered := turn(t, o, "sample")
			if !strings.Contains(recovered, "Colour violet.") || strings.Count(recovered, "\n[") != 12 ||
				recovered != turn(t, o, "sample") {
				t.Fatal(recovered)
			}
			stale := o
			stale.Checked = sampleToken(t, revised)
			if failure == "damaged" {
				stale.Request, stale.Checked = stale.Checked, ""
				stale.Findings = []string{"5=Previously unseen"}
			}
			run(t, stale, "sample", "stale", true)
			o.Checked = sampleToken(t, recovered)
			flag := o
			flag.Request, flag.Checked = o.Checked, ""
			flag.Findings = []string{"5=Check the extra pair"}
			run(t, flag, "sample", "Flagged", false)
			review := o
			review.Checked = ""
			run(t, review, "review", "5=Check the extra pair", false)
			review.Dismiss = sampleToken(t, revised)
			run(t, review, "review", "Dismissed", false)
			run(t, o, "sample", "Samples checked: 1/1", false)
			if approval := groupFile(t, dir+"sample.checked"); approval != sampleToken(t, revised) {
				t.Fatal("confirmation no longer identifies the approval")
			}
		})
	}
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
	if strings.Count(out, "Color ") != 12 || strings.Contains(out, "Source ") {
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
		run(t, o, "sample", "No work", false)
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
