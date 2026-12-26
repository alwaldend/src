package translation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// groupFile reads a fixture file whose absence invalidates the test.
func groupFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestStageGroup prepares reviewed previews, unchanged pins and explicit corrections together.
func TestStageGroup(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Story\n\n[Story · Author](https://example.org/c)\n\n小遠跑了。\n")
	pins := groupFile(t, "books/story/files.json")
	run(t, o, "normalize", "changed: 1", false)
	o.Stage, o.Entry, o.Limit, o.Input = true, "0037", 3, "edits"
	const edit = "edits/0065/zh-Hant.md"
	put(t, edit, "---\ntitle: Note\nsource: https://other.example/note\n---\n\n多謝。\n")
	run(t, o, "prepare", "3 new", false)
	if groupFile(t, "out/test/0037/source.md") != groupFile(t, "out/test/originals/0037/zh-Hant.md") ||
		groupFile(t, "out/test/0038/source.md") != groupFile(t, "bazel-bin/books/story/0038/zh-Hant.md") {
		t.Fatal("prepared source differs from preview or unchanged pin")
	}
	source := groupFile(t, "out/test/0065/source.md")
	if !strings.Contains(source, "多謝。") || !strings.Contains(source, "original_source: \"https://example.org/note\"") {
		t.Fatalf("lost correction or provenance: %s", source)
	}
	if groupFile(t, "books/story/files.json") != pins {
		t.Fatal("preparation changed pins")
	}
	for _, path := range []string{"0037/en.md", "0037/bilingual.review", "0038/correction"} {
		if _, err := os.Stat("out/test/" + path); !os.IsNotExist(err) {
			t.Fatalf("unexpected %s after preparation: %v", path, err)
		}
	}
	put(t, "out/test/0065/en.md", "draft")
	run(t, o, "prepare", "0 new", false)
	const frozen = "out/test/0065/frozen"
	receipt := groupFile(t, frozen)
	if err := os.Remove(frozen); err != nil {
		t.Fatal(err)
	}
	run(t, o, "prepare", "0065", true)
	put(t, frozen, receipt)
	put(t, edit, "---\ntitle: Note\nsource: https://other.example/note\n---\n\n謝謝。\n")
	run(t, o, "prepare", "0065", true)
	if groupFile(t, "out/test/0065/source.md") != source || groupFile(t, "out/test/0065/en.md") != "draft" {
		t.Fatal("overwrote a staged correction or draft")
	}
}

// TestStagePreflight rejects invalid group members before releasing earlier entries.
func TestStagePreflight(t *testing.T) {
	o := fixture(t)
	o.Stage, o.Entry, o.Limit = true, "0037", 2
	replaceSource(t, "0038", "# Title\n\n[Story · Author](https://example.org/c)\n\n謝謝。\n")
	run(t, o, "prepare", "preview", true)
	preview := o
	preview.Stage, preview.Entry = false, ""
	run(t, preview, "normalize", "changed: 1", false)
	const path = "out/test/originals/0038/zh-Hant.md"
	clean := groupFile(t, path)
	put(t, path, clean+"Extra.\n")
	run(t, o, "prepare", "preview", true)
	put(t, path, clean)
	put(t, path+".review", "stale")
	run(t, o, "prepare", "preview", true)
	run(t, preview, "normalize", "changed: 1", false)
	put(t, "out/test/0038/en.md", "unrelated draft")
	run(t, o, "prepare", "0038", true)
	put(t, "bazel-bin/books/story/0038/zh-Hant.md", "changed")
	run(t, o, "prepare", "digest", true)
	if _, err := os.Stat("out/test/0037"); !os.IsNotExist(err) || groupFile(t, "out/test/0038/en.md") != "unrelated draft" {
		t.Fatal("changed the workspace despite a failed preflight")
	}
}

// TestStageBounds rejects truncated and implicit ranges and unpublished readback.
func TestStageBounds(t *testing.T) {
	o := fixture(t)
	for _, op := range []string{"prepare", "readback"} {
		o.Stage, o.Entry, o.Limit = op == "prepare", "", 1
		run(t, o, op, "--entry", true)
		o.Entry, o.Limit = "0065", 0
		run(t, o, op, "--limit", true)
		o.Limit = 2
		run(t, o, op, "0065", true)
	}
	o.Limit = 1
	run(t, o, "readback", "0065", true)
}

// TestReadbackGroup verifies managed copies and the prior approvals for both publication modes.
func TestReadbackGroup(t *testing.T) {
	o := fixture(t)
	var pins manifest
	if err := json.Unmarshal([]byte(groupFile(t, "books/story/files.json")), &pins); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"0037", "0038"} {
		o.Entry, o.Input = id, ""
		if id == "0037" {
			o.Input = "repair.md"
			put(t, o.Input, "---\ntitle: 第37章\nsource: https://other.example/37\n---\n\n小遠跑了。\n\n他有3本書。\n")
		}
		run(t, o, "prepare", id, false)
		put(t, "out/test/"+id+"/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
		o.Accept = true
		run(t, o, "validate", id, false)
		approve(t, o, id)
		for lang, file := range map[string]string{"en": "ready", "zh-Hant": "source"} {
			// Publication never rewrites an unchanged source to match the draft.
			if id == "0038" && lang == "zh-Hant" {
				continue
			}
			data := groupFile(t, "out/test/"+id+"/"+file+".md")
			key := id + "/" + lang + ".md"
			put(t, "bazel-bin/books/story/"+key, data)
			pins.Integrity[key] = digest([]byte(data))
		}
	}
	raw, err := json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
	o.Entry, o.Limit, o.Accept = "0037", 2, false
	run(t, o, "readback", "Verified: 2", false)
	o.Stage = true
	run(t, o, "prepare", "published", true)
	o.Stage = false
	for _, path := range []string{
		"bazel-bin/books/story/0037/zh-Hant.md", "bazel-bin/books/story/0038/en.md",
		"out/test/0037/correction", "out/test/0038/source.md", "out/test/0038/en.md",
		"out/test/0038/ready.md", "out/test/0038/review", "out/test/0038/bilingual.review",
		"out/test/0038/base", "out/test/0038/frozen",
	} {
		t.Run(path, func(t *testing.T) {
			old := groupFile(t, path)
			defer put(t, path, old)
			put(t, path, old+"modified")
			id := "0038"
			if strings.Contains(path, "/0037/") {
				id = "0037"
			}
			run(t, o, "readback", id, true)
		})
	}
	replaceSource(t, "0038", "# Changed\n\nAltered after review.")
	run(t, o, "readback", "0038", true)
	const changed = "# Changed\n\nDifferent translation."
	put(t, "bazel-bin/books/story/0037/en.md", changed)
	pins.Integrity["0037/en.md"] = digest([]byte(changed))
	raw, err = json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
	run(t, o, "readback", "0037", true)
}

// TestStageAfterSingle preserves unchanged heading-only Markdown across both paths.
func TestStageAfterSingle(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Story\n\nOne")
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Stage = true
	run(t, o, "prepare", "0 new", false)
	if groupFile(t, "out/test/0037/source.md") != "# Story\n\nOne" {
		t.Fatal("single preparation reformatted the pinned source")
	}
}

// TestStageManualRepair can stage a reviewed repair that normalization cannot make.
func TestStageManualRepair(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "---\ntitle: T\nsource: https://example.org/c\n---\n\nStory. Remember TWKAN.com Later.\n")
	o.Stage, o.Entry, o.Limit = true, "0037", 1
	run(t, o, "prepare", "ambiguous", true)
	o.Input = "repairs"
	put(t, "repairs/0037/zh-Hant.md", "---\ntitle: T\nsource: https://example.org/c\n---\n\nStory. Later.\n")
	run(t, o, "prepare", "1 new", false)
	if !strings.Contains(groupFile(t, "out/test/0037/source.md"), "Story. Later.") {
		t.Fatal("reviewed repair lost")
	}
}

// TestRepairAfterPublication distinguishes an earlier approved correction from
// an unrelated new source that happens to have the same title and URL.
func TestRepairAfterPublication(t *testing.T) {
	for name, changed := range map[string]bool{"follow-up repair": false, "changed upstream": true} {
		t.Run(name, func(t *testing.T) {
			o := fixture(t)
			o.Entry, o.Input, o.Accept = "0037", "repair.md", true
			put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠跑了。")
			turn(t, o, "prepare")
			put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.")
			turn(t, o, "validate")
			approve(t, o, o.Entry)
			published := groupFile(t, "out/test/0037/source.md")
			replaceSource(t, o.Entry, published)
			var pins manifest
			if err := json.Unmarshal([]byte(groupFile(t, "books/story/files.json")), &pins); err != nil {
				t.Fatal(err)
			}
			pins.Integrity["0037/en.md"] = digest([]byte(groupFile(t, "out/test/0037/ready.md")))
			data, err := json.Marshal(pins)
			if err != nil {
				t.Fatal(err)
			}
			put(t, "books/story/files.json", string(data))
			updated := strings.Replace(published, "小遠跑了。", "小遠走了。", 1)
			if changed {
				replaceSource(t, o.Entry, updated)
				put(t, o.Input, published)
				run(t, o, "prepare", "stale workspace", true)
				return
			}
			put(t, o.Input, updated)
			// Simulate an interruption before the new base can be installed.
			w := workflow{Options: o, pins: pins}
			frozen := []byte(groupFile(t, "out/test/0037/frozen"))
			if err := w.stageRepair(o.Entry, []byte(updated), frozen); err != nil {
				t.Fatal(err)
			}
			run(t, o, "prepare", "0037", false)
			if groupFile(t, "out/test/0037/source.md") != updated {
				t.Fatal("follow-up repair missing")
			}
		})
	}
}
