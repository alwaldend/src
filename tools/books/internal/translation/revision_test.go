package translation

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestEditionCredit checks both a new draft and a translation from the previously published edition.
func TestEditionCredit(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Input, o.Accept = "0037", "edition.md", true
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://second.example/1\n---\n\n小遠跑了。\n\n他有3本書。")
	const draft = "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books."
	run(t, o, "prepare", o.Entry, false)
	put(t, "out/test/0037/en.md", draft)
	run(t, o, "validate", o.Entry, false)
	ready := groupFile(t, "out/test/0037/ready.md")
	if !strings.Contains(ready, "source: \"https://second.example/1\"\noriginal_source: \"https://example.org/0037\"") {
		t.Fatalf("lost edition credit: %s", ready)
	}
	put(t, "out/test/0037/en.md", strings.Replace(ready, "https://example.org/0037", "https://wrong.example", 1))
	run(t, o, "validate", "original source", true)
}

// TestLegacyReplacement simulates a fully reviewed release from before credits were carried over.
func TestLegacyReplacement(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Input, o.Accept, o.Limit = "0037", "edition.md", true, 1
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://second.example/1\n---\n\n小遠跑了。\n\n他有3本書。")
	run(t, o, "prepare", o.Entry, false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "validate", o.Entry, false)
	approve(t, o, o.Entry)
	const dir = "out/test/0037/"
	ready := groupFile(t, dir+"ready.md")
	old := strings.Replace(ready, "original_source: \"https://example.org/0037\"\n", "", 1)
	record := strings.Replace(groupFile(t, dir+"review"), digest([]byte(ready)), digest([]byte(old)), 1)
	put(t, dir+"ready.md", old)
	put(t, dir+"review", record)
	put(t, dir+"bilingual.review", digest([]byte(record)))
	batch := o
	batch.Entry, batch.Batch = "", true
	run(t, batch, "validate", "revalidate", true)
	o.Writer = "./unused"
	run(t, o, "publish", "revalidate", true)
	run(t, o, "validate", o.Entry, false)
	run(t, batch, "validate", "Checked: 1", false)
	run(t, o, "publish", "bilingual", true)
}

// publishedFixture constructs a published pair with a verifiable independent review.
func publishedFixture(t *testing.T) Options {
	t.Helper()
	o := fixture(t)
	o.Entry, o.Accept, o.Limit = "0037", true, 1
	run(t, o, "prepare", o.Entry, false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "validate", o.Entry, false)
	approve(t, o, o.Entry)
	var pins manifest
	if err := json.Unmarshal([]byte(groupFile(t, "books/story/files.json")), &pins); err != nil {
		t.Fatal(err)
	}
	old := groupFile(t, "out/test/0037/ready.md")
	put(t, "bazel-bin/books/story/0037/en.md", old)
	pins.Integrity["0037/en.md"] = digest([]byte(old))
	data, err := json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(data))
	run(t, o, "readback", "Verified: 1", false)
	o.Work, o.Input = "out/new", "edition.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://second.example/1\n---\n\n小遠走了。\n\n他有3本書。")
	run(t, o, "prepare", o.Entry, false)
	return o
}

// TestPublishedCredit requires explicit, accurate provenance without manual draft rewrites.
func TestPublishedCredit(t *testing.T) {
	o := publishedFixture(t)
	run(t, o, "validate", o.Entry, false)
	ready := groupFile(t, "out/new/0037/ready.md")
	if !strings.Contains(ready, "source: \"https://second.example/1\"\noriginal_source: \"https://example.org/0037\"") {
		t.Fatal(ready)
	}
}

// TestPriorWorkChecksGlossary disallows abbreviated coverage after findings change.
func TestPriorWorkChecksGlossary(t *testing.T) {
	o := publishedFixture(t)
	run(t, o, "validate", o.Entry, false)
	o.Start, o.Limit, o.PriorWork = 1, 125, "out/test"
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | name |\n")
	run(t, o, "compare", "revalidate", true)
	run(t, o, "validate", "Yuanzi", false)
	run(t, o, "compare", "check 小遠 → Yuanzi", false)
	approve(t, o, o.Entry)
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan | name |\n")
	o.Writer, o.Limit = "./unused", 1
	run(t, o, "publish", "revalidate", true)
}

// TestPriorWork requires an exact prior publication and never grants approval by displaying edits.
func TestPriorWork(t *testing.T) {
	o := publishedFixture(t)
	run(t, o, "validate", o.Entry, false)
	o.Start, o.Limit, o.PriorWork = 1, 125, "out/test"
	out := turn(t, o, "compare")
	for _, want := range []string{"Source before: 小遠跑了。", "Source after: 小遠走了。", "[2] 他有3本書。", "https://second.example/1", "https://example.org/0037", "Through 2:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s: %s", want, out)
		}
	}
	checked := o
	checked.PriorWork = ""
	_, key, _ := strings.Cut(turn(t, checked, "review"), "Fingerprint: ")
	checked.Approve = strings.TrimSpace(key)
	run(t, checked, "review", "checkpoint", true)
	checked.Checkpoint = lastThrough(t, out)
	run(t, checked, "compare", "Saved", false)
	checked.Checkpoint = ""
	run(t, checked, "review", "Approved", false)
	put(t, "out/test/0037/bilingual.review", "obsolete")
	run(t, o, "compare", "approval", true)
}

// TestPriorWorkRejectsChanges requires a new read when the English or block order changes.
func TestPriorWorkRejectsChanges(t *testing.T) {
	for _, change := range []string{"translation", "order", "title"} {
		t.Run(change, func(t *testing.T) {
			o := publishedFixture(t)
			const path = "out/new/0037/en.md"
			draft := groupFile(t, path)
			want := "changed translation or alignment"
			switch change {
			case "translation":
				put(t, path, strings.Replace(draft, "ran.", "walked.", 1))
			case "order":
				o.Work = "out/reordered"
				put(t, o.Input, "---\ntitle: 第37章\nsource: https://second.example/1\n---\n\n他有3本書。\n\n小遠跑了。")
				run(t, o, "prepare", o.Entry, false)
			case "title":
				put(t, path, strings.ReplaceAll(draft, "Chapter 37", "A Different Chapter"))
				want = "changed title"
			}
			run(t, o, "validate", o.Entry, false)
			o.Start, o.Limit, o.PriorWork = 1, 125, "out/test"
			run(t, o, "compare", want, true)
		})
	}
}

// TestPriorWorkAuthor binds the abbreviated checkpoint to the inspected translation credit.
func TestPriorWorkAuthor(t *testing.T) {
	o := publishedFixture(t)
	run(t, o, "validate", o.Entry, false)
	o.Start, o.Limit, o.PriorWork = 1, 125, "out/test"
	stamp := lastThrough(t, turn(t, o, "compare"))
	const path = "out/new/0037/en.md"
	put(t, path, strings.Replace(groupFile(t, path), "---\n", "---\nauthor: New Author\n", 1))
	run(t, o, "validate", o.Entry, false)
	o.PriorWork, o.Checkpoint = "", stamp
	run(t, o, "compare", "checkpoint mismatch", true)
}
