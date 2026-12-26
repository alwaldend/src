package translation

import (
	"strings"
	"testing"
)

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
