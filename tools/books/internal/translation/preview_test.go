package translation

import (
	"os"
	"strings"
	"testing"
)

// TestTranslatorHistory checks the next range against current bilingual approvals.
func TestTranslatorHistory(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Story\n\n夢幻谷失火。\n\n小遠跑了。\n\n小遠去了夢幻谷。")
	replaceSource(t, "0038", "# Journey\n\n小遠。\n\n他們去夢幻谷。")
	o.Entry, o.Limit = "0037", 1
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Story\n\nDream Valley burned.\n\nLittle Yuan ran.\n\nLittle Yuan went.")
	o.Accept = true
	turn(t, o, "validate")
	o.Entry, o.Accept = "0038", false
	turn(t, o, "prepare")
	o.Role = "translator"
	first := turn(t, o, "next")
	if strings.Contains(first, "Earlier usage") || !strings.Contains(first, "|小遠|Little Yuan|") {
		t.Fatal(first)
	}
	o.At, o.Chunk = cursor(t, first), strings.NewReader("# Journey\n\nLittle Yuan.")
	if got := turn(t, o, "advance"); strings.Contains(got, "Dream Valley") {
		t.Fatalf("used unapproved translation: %s", got)
	}
	o.At, o.Chunk = "", nil
	approve(t, o, "0037")
	got := turn(t, o, "next")
	if strings.Contains(got, "Little Yuan went.") {
		t.Fatal(got)
	}
	for _, want := range []string{"Earlier usage", "0037", "夢幻谷失火。", "Dream Valley burned.", "[2] 他們去夢幻谷。"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q from %s", want, got)
		}
	}
	put(t, o.Work+"/0037/en.md", "# Changed\n\nDream Valley burned.\n\nLittle Yuan ran.")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Dream Valley") || cursor(t, stale) != cursor(t, got) {
		t.Fatalf("stale usage or changed cursor: %s", stale)
	}
}

// TestTranslatorHistoryPins checks both language pins, glossary precedence and
// the output budget without relying on the previous chapter's ending.
func TestTranslatorHistoryPins(t *testing.T) {
	o := fixture(t)
	names := []string{"小遠", "青蓮寺", "夢幻谷", "黃河村", "天安門", "張大夫", "北海城", "金山寺", "大王山"}
	replaceSource(t, "0037", "# Story\n\n"+strings.Join(names, "。\n\n")+"。")
	replaceSource(t, "0038", "# Journey\n\n第一天。\n\n"+strings.Join(names, "，")+"。")
	target := "# Story\n\nOld name.\n\nLotus Temple.\n\nDream Valley.\n\nYellow River Village.\n\nTiananmen.\n\nDoctor Zhang.\n\nNorth Sea City.\n\nGold Mountain Temple.\n\nKing Mountain."
	path := "bazel-bin/" + o.Book + "/0037/en.md"
	put(t, path, target)
	manifest := o.Book + "/files.json"
	put(t, manifest, strings.Replace(groupFile(t, manifest), `"integrity":{`, `"integrity":{"0037/en.md":"`+digest([]byte(target))+`",`, 1))
	o.Entry, o.Role = "0038", "translator"
	turn(t, o, "prepare")
	put(t, o.Work+"/0038/en.md", "# Journey\n\nDay one.")
	got := turn(t, o, "next")
	if !strings.Contains(got, "Lotus Temple.") || strings.Contains(got, "Old name.") ||
		!strings.Contains(got, "|小遠|Little Yuan|") || strings.Count(got, "0037") != 4 {
		t.Fatal(got)
	}
	put(t, path, target+" changed")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Earlier usage") {
		t.Fatal(stale)
	}
	put(t, path, target)
	put(t, "bazel-bin/"+o.Book+"/0037/zh-Hant.md", "# Changed\n\n青蓮寺。")
	if stale := turn(t, o, "next"); strings.Contains(stale, "Earlier usage") {
		t.Fatal(stale)
	}
}

// TestTranslatorHistoryShortName keeps a repeated two-character city name
// even when its rendering is a single word at the start of a sentence.
func TestTranslatorHistoryShortName(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n廣州。")
	replaceSource(t, "0038", "# New\n\n去廣州。\n\n廣州很遠。")
	o.Entry, o.Accept = "0037", true
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Old\n\nGuangzhou.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	o.Entry, o.Role, o.Accept = "0038", "translator", false
	turn(t, o, "prepare")
	got := turn(t, o, "next")
	if !strings.Contains(got, "廣州。 → Guangzhou.") {
		t.Fatal(got)
	}
	sample := o
	sample.Entry, sample.Role, sample.Limit = "0037", "", 1
	sample.Request = sampleToken(t, turn(t, sample, "sample"))
	sample.Findings = []string{"1=Check city name"}
	turn(t, sample, "sample")
	if got := turn(t, o, "next"); strings.Contains(got, "Earlier usage") {
		t.Fatalf("included a disputed precedent: %s", got)
	}
}

// TestPreviewContinuity starts an independent reader without advancing the translator.
func TestPreviewContinuity(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	turn(t, o, "prepare")
	put(t, o.Work+"/0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	turn(t, o, "submit")
	o.Entry = "0038"
	turn(t, o, "prepare")
	put(t, o.Book+"/glossary.md", "Use past tense.\n\n| 小遠 | Little Yuan | name |\n| 小李 | Little Li | name |")
	put(t, o.Work+"/notes.md", "Old plot\n- [ ] Which river?\nDay 1\nDay 2\nDay 3\n")
	put(t, o.Work+"/arc.md", "He is on the bridge.")
	if strings.Contains(turn(t, o, "preview"), "Little Yuan") {
		t.Fatal("routine previews repeated opening context")
	}
	o.Continuity = true
	out := turn(t, o, "preview")
	for _, want := range []string{"Use past tense.", "小遠", "Which river?", "Day 3", "on the bridge", "Ending 0037", "He had three books."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s from %s", want, out)
		}
	}
	if strings.Contains(out, "Old plot") || strings.Contains(out, "Little Li") {
		t.Fatal(out)
	}
	if _, err := os.Stat(o.Work + "/0038/drafting.start"); !os.IsNotExist(err) {
		t.Fatal("reviewer started the drafting clock")
	}
}

// TestPreview checks that the reviewer can spot recurring new terms before a draft exists.
func TestPreview(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Source\n\n小遠，夢幻谷。\n\n夢幻谷。\n\n夢幻谷。\n\n小遠。\n\n小遠。")
	o.Entry, o.Limit = "0037", 1
	run(t, o, "preview", "prepare", true)
	turn(t, o, "prepare")
	got := turn(t, o, "preview")
	if !strings.Contains(got, "0037") || !strings.Contains(got, "夢幻谷 (3 blocks, first 1)") || strings.Contains(got, "小遠 (") || strings.Count(got, "blocks, first") != 1 {
		t.Fatalf("unhelpful terminology preview: %s", got)
	}
	put(t, o.Work+"/0037/source.md", "# Changed\n\n變更。")
	run(t, o, "preview", "changed reference", true)
}

// TestPreviewGroup keeps repeated words in one paragraph out of the suggestions.
func TestPreviewGroup(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0038", "# Source\n\n廣州廣州廣州。")
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Entry, o.Limit = "0037", 2
	got := turn(t, o, "preview")
	if !strings.Contains(got, "0037") || !strings.Contains(got, "0038") || strings.Contains(got, "廣州 (") {
		t.Fatalf("unexpected group preview: %s", got)
	}
}

// TestPreviewRecent filters common prose seen in an earlier frozen source.
func TestPreviewRecent(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0038", "# Source\n\n跑了，木王爺。\n\n跑了，木王爺！\n\n跑了，木王爺？")
	o.Limit = 1
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "prepare")
	}
	got := turn(t, o, "preview")
	if !strings.Contains(got, "木王爺 (3") || strings.Contains(got, "跑了 (") {
		t.Fatalf("recent language repeated: %s", got)
	}
}
