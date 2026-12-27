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

// TestTraditionalSpelling locates suspect phrases in the title and prose without changing the source.
func TestTraditionalSpelling(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	const source = "# 最后一天\n\n要么坐后座，要么走。\n\n那么，事后屬于誰？\n\n成為龍王后，相當于住在村里。\n\n看見身影后，他從包里取出書。\n\n包里還有。"
	replaceSource(t, o.Entry, source)
	for _, op := range []string{"scan", "normalize", "prepare"} {
		output := turn(t, o, op)
		for _, want := range []string{
			"最后 → 最後 in title", "要么 → 要麼 at 1", "后座 → 後座 at 1",
			"那么 → 那麼 at 2", "事后 → 事後 at 2", "屬于 → 屬於 at 2",
			"成為龍王后 → 成為龍王後 at 3", "相當于 → 相當於 at 3", "住在村里 → 住在村裡 at 3",
			"身影后 → 身影後 at 4", "包里 → 包裡 at 4-5",
		} {
			if !strings.Contains(output, want) {
				t.Errorf("%s missing %q in %s", op, want, output)
			}
		}
	}
	if groupFile(t, "out/test/0037/source.md") != source {
		t.Fatal("spelling warnings changed the frozen original")
	}
}

// TestTraditionalSpellingContext excludes titles, surnames, distances, villages and Simplified Chinese.
func TestTraditionalSpellingContext(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	replaceSource(t, o.Entry, "# 太后與王后\n\n皇后、影后、天后、后羿、于先生、鮮于、陶萬里、巴里。\n\n"+
		"見了后羿，也見過于先生和林里長。汽車里程。\n\n十里、五公里、兩海里，村里長、鄉里、鄰里。\n\n要麼留在家裡，要麼事後上車。")
	run(t, o, "scan", "flagged: 0", false)
	o.From = "zh-Hans"
	replacePinned(t, o.Entry+"/zh-Hans.md", "# 最后一天\n\n要么坐后座，要么留在家里。")
	run(t, o, "scan", "flagged: 0", false)
	o.From = "zh-Hant-TW"
	replacePinned(t, o.Entry+"/zh-Hant-TW.md", "# 最后一天\n\n要么坐后座，要么留在家里。")
	run(t, o, "scan", "要么 → 要麼", false)
}

// TestStageTraditionalSpelling checks the selected group sources including explicit replacements.
func TestStageTraditionalSpelling(t *testing.T) {
	o := fixture(t)
	o.Stage, o.Entry, o.Limit, o.Input = true, "0037", 2, "repairs"
	replaceSource(t, "0037", "# T\n\n家里。")
	replaceSource(t, "0038", "---\ntitle: T\nsource: https://example.org/c\n---\n\n那么。")
	put(t, "repairs/0038/zh-Hant.md", "---\ntitle: T\nsource: https://example.org/c\n---\n\n眼眸里。")
	output := turn(t, o, "prepare")
	if !strings.Contains(output, "0037 check Traditional spelling 家里 → 家裡 at 1") ||
		!strings.Contains(output, "0038 check Traditional spelling 眸里 → 眸裡 at 1") ||
		strings.Contains(output, "那么") {
		t.Fatalf("wrong staged warnings: %s", output)
	}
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

// TestTraditionalCompounds catches conversion across word boundaries and
// distinguishes a bell from a surname or an expression of affection.
func TestTraditionalCompounds(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	const source = "# 歸氣鍾\n\n陣法禁製造詣。\n\n這一門擅制器，敲鍾警告。\n\n穩穩噹噹。\n\n感知被壓製得很厲害。\n\n感知壓製得厲害。"
	replaceSource(t, o.Entry, source)
	for _, op := range []string{"scan", "normalize", "prepare"} {
		output := turn(t, o, op)
		for _, want := range []string{
			"歸氣鍾 → 歸氣鐘 in title", "禁製造詣 → 禁制造詣 at 1",
			"擅制器 → 擅製器 at 2", "敲鍾 → 敲鐘 at 2", "穩穩噹噹 → 穩穩當當 at 3",
			"感知被壓製得 → 感知被壓制得 at 4", "感知壓製得 → 感知壓制得 at 5",
		} {
			if !strings.Contains(output, want) {
				t.Errorf("%s missing %q in %s", op, want, output)
			}
		}
	}
	if groupFile(t, "out/test/0037/source.md") != source {
		t.Fatal("spelling warnings changed the frozen original")
	}
}

// TestTraditionalCompoundContext leaves valid compounds alone in the same paragraph.
func TestTraditionalCompoundContext(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	replaceSource(t, o.Entry, "# 鍾先生敲鐘\n\n鍾意、情有獨鍾、一見鍾情。叮噹！噹噹噹噹！\n\n餅乾壓製得很薄。製造法器。用控制器調整。")
	run(t, o, "scan", "flagged: 0", false)
}
