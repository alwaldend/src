package translation

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// comparisonFixture binds the witness and alignment to an editor's local preview.
func comparisonFixture(t *testing.T, body, witness, alignment string) Options {
	t.Helper()
	o := fixture(t)
	o.Entry = "0037"
	o.Input = "comparison/0037"
	setComparison(t, o, body, witness, alignment)
	return o
}

// setComparison updates both checked input digests and the pinned chapter.
func setComparison(t *testing.T, o Options, body, witness, alignment string) {
	t.Helper()
	preview := "# 第37章\n\n" + body + "\n"
	replaceSource(t, o.Entry, preview)
	put(t, o.Input+"/text.txt", witness)
	put(t, o.Input+"/alignment.tsv", alignment)
	put(t, o.Input+"/metadata.json", fmt.Sprintf(
		`{"url":"https://example.org/37","sha256":"%x","preview_sha256":"%x"}`,
		sha256.Sum256([]byte(witness)), sha256.Sum256([]byte(preview))))
}

// TestSeparatorOrnaments includes decorative breaks and excludes quoted pauses.
func TestSeparatorOrnaments(t *testing.T) {
	o := comparisonFixture(t, "※※※\n\n「……」", "• • •\n“……”\n", "1\t1\n2\t2\n")
	run(t, o, "separators", "preview [1:※※※] witness [1:• • •]", false)
	run(t, o, "separators", "1 separator difference", false)
}

// TestSeparatorCleanSource compares the pinned original when normalization makes no edit.
func TestSeparatorCleanSource(t *testing.T) {
	o := comparisonFixture(t, "甲", "甲\n", "1\t1\n")
	run(t, o, "normalize", "changed: 0", false)
	run(t, o, "separators", "0 separator differences", false)
	put(t, o.Work+"/originals/0037/zh-Hant.md", "# 第37章\n\n甲\n")
	put(t, o.Input+"/0037/zh-Hant.md", "unexpected override")
	run(t, o, "separators", "0 separator differences", false)
	put(t, "bazel-bin/books/story/0037/zh-Hant.md", "# 第37章\n\n乙\n")
	run(t, o, "separators", "digest mismatch", true)
}

// TestSeparatorPreview requires the exact normalization receipt for the current pin,
// even if a different original normalizes to identical preview bytes.
func TestSeparatorPreview(t *testing.T) {
	o := comparisonFixture(t, "甲", "甲\n", "1\t1\n")
	replaceSource(t, o.Entry, "# 第37章\n\n記住本站域名：ＴＷＫＡＮ．ＣＯＭ\n\n甲\n")
	put(t, o.Work+"/originals/0037/zh-Hant.md", "# 第37章\n\n甲\n")
	run(t, o, "separators", "receipt", true)
	run(t, o, "normalize", "changed: 1", false)
	run(t, o, "separators", "0 separator differences", false)
	path := o.Work + "/originals/0037/zh-Hant.md"
	preview := groupFile(t, path)
	put(t, path, "# 第37章\n\n乙\n")
	run(t, o, "separators", "preview differs", true)
	put(t, path, preview)
	replaceSource(t, o.Entry, "# 第37章\n\n記住本站域名：twkan.com\n\n甲\n")
	run(t, o, "separators", "stale preview", true)
}

// TestSeparatorDecisionChanges keeps the same differing ranges while changing
// the mark, its context or the alignment of the surrounding prose.
func TestSeparatorDecisionChanges(t *testing.T) {
	const preview = "甲\n\n乙\n\n——"
	const witness = "甲\n乙\n……\n"
	const alignment = "1\t1\n2\t2\n3\t3\n"
	o := comparisonFixture(t, preview, witness, alignment)
	line, _, _ := strings.Cut(turn(t, o, "separators"), "\n")
	columns := strings.Split(line, "\t")
	if len(columns) != 5 || len(columns[3]) != 64 {
		t.Fatalf("missing comparison fingerprint: %q", line)
	}
	o.Decisions = "decisions.tsv"
	put(t, o.Decisions, strings.Join(columns[:4], "\t")+"\tKeep the double dash.\n")
	run(t, o, "separators", "Keep the double dash.", false)
	setComparison(t, o, preview, "甲\n乙\n………\n", alignment)
	run(t, o, "separators", "stale decision", true)
	setComparison(t, o, "丙\n\n乙\n\n——", witness, alignment)
	run(t, o, "separators", "stale decision", true)
	setComparison(t, o, preview, witness, "1-2\t1-2\n3\t3\n")
	run(t, o, "separators", "stale decision", true)
}

// TestSeparators distinguishes breaks from speech and keeps exact locations
// through gaps, joins and changes in both the kind and number of marks.
func TestSeparators(t *testing.T) {
	o := comparisonFixture(t,
		"「……」\n\n他說……\n\n=—=—\n\n——\n\n天亮了。\n\n———\n\n……",
		"“……”\n……\n他说……\n……\n天亮了。\n———\n———\n……\n",
		"1\t1\n-\t2\n2\t3\n3\t4\n4\t-\n5\t5\n6\t6-7\n7\t8\n")
	out := turn(t, o, "separators")
	for _, want := range []string{
		"0037\t-\t2\t", "preview [] witness [2:……]",
		"0037\t3\t4\t", "preview [3:=—=—] witness [4:……]",
		"0037\t4\t-\t", "preview [4:——] witness []",
		"0037\t6\t6-7\t", "preview [6:———] witness [6:——— 7:———]",
		"4 separator differences",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
}

// TestSeparatorPlacement catches moved breaks within a joined range and
// distinguishes an extra ellipsis character from an extra paragraph.
func TestSeparatorPlacement(t *testing.T) {
	o := comparisonFixture(t, "天亮了。\n\n……\n\n……", "……\r\n天亮了。\r\n………\r\n", "1-2\t1-2\r\n3\t3\r\n")
	run(t, o, "separators", "preview [2:……] witness [1:……]", false)
	run(t, o, "separators", "preview [3:……] witness [3:………]", false)
}

// TestSeparatorDecisions ties one nonempty reason to each differing alignment row.
func TestSeparatorDecisions(t *testing.T) {
	o := comparisonFixture(t, "天亮了。\n\n17\n\n—", "天亮了。\n", "1\t1\n2-3\t-\n")
	o.Decisions = "decisions.tsv"
	const fingerprint = "5b086434d583ced5650acb6c166f8d592c242cff80414be2c9f913712a1a1b76"
	other := "0038\t2-3\t-\t" + strings.Repeat("a", 64) + "\tKeep this other break.\n"
	reason := "0037\t2-3\t-\t" + fingerprint + "\tDrop the dash between replies.\n"
	put(t, o.Decisions, other+reason)
	run(t, o, "separators", "preview [3:—] witness []\tDrop the dash between replies.", false)
	for want, data := range map[string]string{
		"missing decision":   other,
		"duplicate decision": reason + reason,
		"stale decision":     reason + "0037\t1\t1\t" + fingerprint + "\tNo longer a break.\n",
		"empty decision":     "0037\t2-3\t-\t" + fingerprint + "\t   \n",
		"UTF-8":              "0037\t2-3\t-\t" + fingerprint + "\t\xff\n",
		"five columns":       "0037\t2-3\t-\tUnbound reason.\n",
	} {
		put(t, o.Decisions, data)
		run(t, o, "separators", want, true)
	}
}

// TestSeparatorAlignment rejects skipped, repeated, reversed and out-of-bounds blocks.
func TestSeparatorAlignment(t *testing.T) {
	o := comparisonFixture(t, "甲\n\n乙", "甲\n乙\n", "1-2\t1-2\n")
	run(t, o, "separators", "0 separator differences", false)
	for _, alignment := range []string{
		"1\t1\n", "1\t1\n1\t2\n", "1-2\t2\n", "-\t-\n1-2\t1-2\n",
		"1-3\t1-2\n", "1\t1\n2-1\t2\n", "1-2\t1-2\t-\n", "1-2\t\n",
	} {
		put(t, o.Input+"/alignment.tsv", alignment)
		run(t, o, "separators", "alignment", true)
	}
}

// TestSeparatorBinding prevents reports from mixing entries or editions.
func TestSeparatorBinding(t *testing.T) {
	o := comparisonFixture(t, "甲", "甲\n", "1\t1\n")
	noInput := o
	noInput.Input = ""
	run(t, noInput, "separators", "--input", true)
	o.Entry = ""
	run(t, o, "separators", "--entry", true)
	o.Entry = "0038"
	put(t, o.Work+"/originals/0038/zh-Hant.md", "# 第37章\n\n乙\n")
	run(t, o, "separators", "preview", true)
	o.Entry = "0037"
	put(t, o.Input+"/text.txt", "乙\n")
	run(t, o, "separators", "witness", true)
}

// TestSpacedOrnaments checks a full-width space inside a Chinese scene break.
func TestSpacedOrnaments(t *testing.T) {
	o := comparisonFixture(t, "※　※　※\n\n回家。", "回家。\n", "1\t-\n2\t1\n")
	run(t, o, "separators", "preview [1:※　※　※] witness []", false)
}
