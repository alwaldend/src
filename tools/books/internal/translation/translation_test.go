package translation

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// put writes an isolated fixture, creating its parent directories.
func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
}

// fixture creates duplicate source headings and a later author note.
func fixture(t *testing.T) Options {
	t.Helper()
	t.Chdir(t.TempDir())
	pins := map[string]string{"cover.png": "unchanged"}
	for _, id := range []string{"0037", "0038", "0065"} {
		body := "---\ntitle: 第37章\nsource: https://example.org/" + id + "\n---\n\n# 第37章\n\n小遠跑了。\n\n他有3本書。\n"
		if id == "0065" {
			body = "---\ntitle: Note\nsource: https://example.org/note\n---\n\n# Note\n\n謝謝。"
		}
		key := id + "/zh-Hant.md"
		put(t, "bazel-bin/books/story/"+key, body)
		sum := sha256.Sum256([]byte(body))
		pins[key] = "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
	}
	data, err := json.Marshal(map[string]any{"integrity": pins})
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(data))
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan | name |\n")
	return Options{Book: "books/story", From: "zh-Hant", To: "en", Work: "out/test", Limit: 10}
}

// run checks the operation and its human-readable progress.
func run(t *testing.T, o Options, op, want string, fail bool) {
	t.Helper()
	var b bytes.Buffer
	err := Run(t.Context(), &b, op, o)
	if (err != nil) != fail {
		t.Fatalf("%s: %v %s", op, err, b.String())
	}
	if err != nil {
		b.WriteString(err.Error())
	}
	if !strings.Contains(b.String(), want) {
		t.Fatalf("%s: %q missing %q", op, b.String(), want)
	}
}

// TestResume verifies stable identities, warnings and reviewed-content invalidation.
func TestResume(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nHe ran.")
	run(t, o, "validate", "block", true)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nHe ran.\n\nHe had four books.")
	o.Hints = true
	run(t, o, "validate", "Little Yuan", false)
	run(t, o, "validate", "number", false)
	run(t, o, "status", "Next: 0037", false)
	o.Accept = true
	run(t, o, "validate", "0037", false)
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nChanged.\n\nOther.")
	run(t, o, "status", "Next: 0037", false)
	put(t, "bazel-bin/books/story/0037/zh-Hant.md", "changed")
	run(t, o, "prepare", "digest", true)
}

// approve simulates the reviewer returning the fingerprint of the inspected pair.
func approve(t *testing.T, o Options, id string) string {
	t.Helper()
	o.Entry, o.Accept, o.Batch, o.Approve = id, false, false, ""
	var b bytes.Buffer
	if err := Run(t.Context(), &b, "review", o); err != nil {
		t.Fatal(err)
	}
	_, key, ok := strings.Cut(b.String(), "Fingerprint: ")
	if !ok {
		t.Fatal(b.String())
	}
	o.FullRead = true
	o.Approve = strings.TrimSpace(key)
	run(t, o, "review", "Approved "+id, false)
	return o.Approve
}

// beforePins exercises a concurrent command after upload and before pin replacement.
type beforePins func()

// Write runs the competing commands while the original publisher still owns its receipt.
func (check beforePins) Write(data []byte) (int, error) {
	if bytes.HasPrefix(data, []byte("Verified receipt ")) {
		check()
	}
	return len(data), nil
}

// TestPublishProtectsApproval keeps a verified writer receipt tied to its approved pair.
func TestPublishProtectsApproval(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit, o.Writer = "0037", 1, "./writer"
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "0037", false)
	key := approve(t, o, o.Entry)
	batch := o
	batch.Entry, batch.Batch = "", true
	run(t, batch, "validate", "Checked: 1", false)
	ready := groupFile(t, "out/test/0037/ready.md")
	put(t, o.Writer, `#!/bin/sh
echo 'path = "books/story/0037/en.md", integrity = "`+digest([]byte(ready))+`",'
`)
	request := o
	request.Accept, request.Reopen, request.Request = false, true, key
	request.Findings = []string{"1=Use the name"}
	repair := o
	repair.Input = "repair.md"
	put(t, repair.Input, strings.Replace(groupFile(t, "out/test/0037/source.md"), "跑", "走", 1))
	checked := false
	check := beforePins(func() {
		checked = true
		t.Run("withdraw", func(t *testing.T) { run(t, request, "review", "lock book", true) })
		t.Run("restage", func(t *testing.T) { run(t, repair, "prepare", "lock book", true) })
	})
	if err := Run(t.Context(), check, "publish", o); err != nil || !checked {
		t.Fatalf("publication failed or skipped writer: %v", err)
	}
	run(t, request, "review", "unpublished", true)
}

// TestPublishPreflight rejects invalid bounds and a reviewed prefix before calling the writer.
func TestPublishPreflight(t *testing.T) {
	o := fixture(t)
	o.Accept, o.Writer = true, "./writer"
	put(t, o.Writer, "#!/bin/sh\necho \"$3\" >>calls\n")
	for _, id := range []string{"0037", "0038", "0065"} {
		run(t, o, "prepare", id, false)
		draft := "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books."
		if id == "0065" {
			draft = "# Note\n\nThank you."
		}
		put(t, "out/test/"+id+"/en.md", draft)
		run(t, o, "validate", id, false)
		approve(t, o, id)
	}
	batch := o
	batch.Batch = true
	run(t, batch, "validate", "Checked: 3", false)
	t.Run("implicit", func(t *testing.T) {
		o.Limit = 2
		run(t, o, "publish", "--entry", true)
	})
	t.Run("truncated", func(t *testing.T) {
		o.Entry, o.Limit = "0037", 4
		run(t, o, "publish", "only 3", true)
	})
	t.Run("out of order", func(t *testing.T) {
		o.Entry, o.Limit = "0038", 1
		run(t, o, "publish", "0037", true)
	})
	t.Run("unchecked second sample", func(t *testing.T) {
		check := o
		check.Entry, check.Limit = "0037", 2
		check.Checked = sampleToken(t, turn(t, check, "sample"))
		run(t, check, "sample", "Entry: 0038", false)
		check.Checked, check.RequireSamples = "", true
		run(t, check, "publish", "blind check", true)
	})
	t.Run("published middle", func(t *testing.T) {
		const path = "books/story/files.json"
		original := groupFile(t, path)
		defer put(t, path, original)
		var pins manifest
		if err := json.Unmarshal([]byte(original), &pins); err != nil {
			t.Fatal(err)
		}
		pins.Integrity["0038/en.md"] = digest([]byte(groupFile(t, "out/test/0038/ready.md")))
		data, err := json.Marshal(pins)
		if err != nil {
			t.Fatal(err)
		}
		put(t, path, string(data))
		o.Entry, o.Limit = "0037", 3
		run(t, o, "publish", "published entry 0038", true)
	})
	put(t, "out/test/0038/en.md", "# Edited\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, batch, "validate", "Checked: 1", false)
	o.Entry, o.Limit = "0037", 3
	run(t, o, "publish", "0038", true)
	if _, err := os.Stat("calls"); !os.IsNotExist(err) {
		t.Fatal("sent a prefix before checking the entire range")
	}
}

// TestPublish retries a partial batch without replacing unrelated pins.
func TestPublish(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		run(t, o, "prepare", id, false)
		put(t, "out/test/"+id+"/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
		o.Accept = true
		run(t, o, "validate", id, false)
	}
	o.Entry, o.Limit, o.Writer = "0037", 2, "./writer"
	batch := o
	batch.Entry, batch.Batch = "", true
	ready, err := os.ReadFile("out/test/0037/ready.md")
	if err != nil {
		t.Fatal(err)
	}
	put(t, o.Writer, `#!/bin/sh
echo "$3" >>calls
case "$3" in *0038*) exit 1;; esac
hash=`+digest(ready)+`
echo "path = \"books/$3\","
echo "integrity = \"$hash\","
`)
	run(t, o, "publish", "batch", true)
	run(t, batch, "validate", "Checked: 2", false)
	run(t, o, "publish", "bilingual", true)
	approve(t, o, "0037")
	run(t, o, "publish", "0038", true)
	if _, err := os.Stat("calls"); !os.IsNotExist(err) {
		t.Fatal("sent a partially approved batch")
	}
	approve(t, o, "0038")
	put(t, "books/story/glossary.md", "revised")
	run(t, o, "publish", "batch", true)
	run(t, batch, "validate", "Checked: 2", false)
	check := o
	check.Checked = sampleToken(t, turn(t, check, "sample"))
	check.Checked = sampleToken(t, turn(t, check, "sample"))
	run(t, check, "sample", "Samples checked: 2/2", false)
	o.RequireSamples = true
	run(t, o, "publish", "0038", true)
	run(t, o, "status", "Published: 1/3", false)
	check.Checked = ""
	run(t, check, "sample", "Samples checked: 2/2", false)
	later := o
	later.Entry = "0065"
	run(t, later, "prepare", "0065", false)
	put(t, "out/test/0065/en.md", "# Note\n\nThank you.")
	run(t, later, "validate", "0065", false)
	approve(t, later, "0065")
	run(t, batch, "validate", "Checked: 2", false)
	data, err := os.ReadFile("books/story/files.json")
	if err != nil || !bytes.Contains(data, []byte("unchanged")) {
		t.Fatalf("lost other pins: %v", err)
	}
	put(t, o.Writer, "#!/bin/sh\necho invalid\n")
	put(t, "out/test/0037/ready.md", "unexpected edit")
	run(t, o, "publish", "0037", true)
	put(t, "out/test/0037/ready.md", string(ready))
	put(t, "books/story/files.json", strings.Replace(string(data), digest(ready), digest([]byte("other version")), 1))
	run(t, check, "sample", "published 0037", true)
	run(t, o, "publish", "published 0037", true)
	put(t, "books/story/files.json", string(data))
	run(t, o, "publish", "receipt", true)
	run(t, o, "status", "Published: 1/3", false)
	ready, err = os.ReadFile("out/test/0038/ready.md")
	if err != nil {
		t.Fatal(err)
	}
	put(t, o.Writer, `#!/bin/sh
echo "$3" >>calls
echo "path = \"books/$3\","
echo 'integrity = "`+digest(ready)+`",'
`)
	run(t, o, "publish", "Uploaded: 1", false)
	run(t, o, "publish", "Uploaded: 0", false)
	run(t, o, "status", "Published: 2/3", false)
	calls, err := os.ReadFile("calls")
	if err != nil || string(calls) != "story/0037/en.md\nstory/0038/en.md\nstory/0038/en.md\n" {
		t.Fatalf("unexpected writer calls: %q, %v", calls, err)
	}
	o.Entry, o.Limit, o.RequireSamples = "0038", 1, false
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0038/en.md", "# Chapter 37\n\nLittle Yuan ran fast.\n\nHe had 3 books.")
	run(t, o, "publish", "needs validation", true)
	run(t, o, "validate", "0038", false)
	run(t, o, "publish", "bilingual", true)
	approve(t, o, "0038")
	o.Limit = 2
	run(t, o, "publish", "revision", true)
	o.Limit = 1
	run(t, o, "publish", "receipt", true)
}

// TestReview checks that corrupted or promotional drafts never become eligible.
func TestReview(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	o.Accept = true
	for _, fail := range []struct {
		// line supplies a suspect block.
		line string
		// want identifies the expected check.
		want string
	}{{"Ｔ ｗ ｋ ａ ｎ", "promotion"}, {"中文", "Chinese"}, {"[lost](broken", "link"}, {"# Extra", "heading"}} {
		put(t, "out/test/0037/en.md", "# Chapter 37\n\n"+fail.line+"\n\nHe had 3 books.")
		run(t, o, "validate", fail.want, true)
	}
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran down the street.\n\nHe had 3 books.")
	run(t, o, "validate", "0037", false)
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0038/en.md", "# Chapter 37\n\nLittle Yuan ran down the street.\n\nHe had 3 books.")
	run(t, o, "validate", "0038", false)
	o.Accept = false
	o.Batch = true
	run(t, o, "validate", "repeats 0037", false)
	run(t, o, "status", "Pending findings: 1", false)
	o.Accept = true
	if out := turn(t, o, "validate"); !strings.Contains(out, "Unchanged batch findings: 1") || strings.Contains(out, "repeats 0037") {
		t.Fatal(out)
	}
	o.Accept = false
	run(t, o, "validate", "Checked: 2", false)
	run(t, o, "status", "Pending findings: 0", false)
	put(t, "out/test/notes.md", "- [ ] Which speaker?\n- [x] Done\n")
	run(t, o, "status", "Open questions: 1", false)
}

// TestUsageAliases includes familiar forms without pulling in unrelated glossary rows.
func TestUsageAliases(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", `| 李追遠 | Li Zhuiyuan | 小遠 and 小遠侯 are Little Yuan. |
| 李三江 | Li Sanjiang | 太爺 is Great-Grandpa. |
| 劉遠 | Liu Yuan | 遠 means distant. |
| 遠子 | Yuanzi | Also 小遠 at home.
| 小遠, 李小遠 | Yuan, Yuan | 小遠 is a nickname. |
`)
	run(t, o, "prepare", "0037", false)
	o.Role, o.Limit = "translator", 1
	out := turn(t, o, "next")
	if !strings.Contains(out, "Little Yuan") || !strings.Contains(out, "Yuanzi") || strings.Contains(out, "Grandpa") ||
		strings.Contains(out, "distant") || strings.Count(out, "nickname") != 1 {
		t.Fatal(out)
	}
}

// TestPairedNames checks that grouped glossary rows still flag omitted names.
func TestPairedNames(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "books/story/glossary.md", "| 小遠, 他 | Little Yuan, he | names |\n")
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nThe boy ran.\n\nHe had 3 books.")
	run(t, o, "validate", "Little Yuan", false)
}

// TestAmbiguousGlossary rejects mismatched lists even when the draft uses none of the terms.
func TestAmbiguousGlossary(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	for _, row := range []string{
		"| 編外隊長, 外隊, 副隊 | unofficial commander, deputy commander |",
		"| 老田頭, 老田 | Old Tian |",
		"| 老田頭, 老田 | Old Tian, Tian, Mr. Tian |",
		"| 老田頭, 老田 | |",
	} {
		put(t, "books/story/glossary.md", "## People\n\n| Source | English |\n| --- | --- |\n"+row+"\n")
		run(t, o, "validate", "books/story/glossary.md:5: ambiguous mapping", true)
	}
	put(t, "books/story/glossary.md", "| 編外隊長, 外隊, 副隊 | unofficial commander, , deputy commander |\n")
	run(t, o, "validate", "glossary.md:1: empty source or target in pair 2", true)
}

// TestGlossaryCoverage checks each alias independently and keeps commas inside a single title.
func TestGlossaryCoverage(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", `| 小遠, 李小遠 | Little Yuan / Yuanzi, Little Yuan | names |
| 《千千闕歌》 | _A Thousand, Thousand Songs_ | song |
`)
	replaceSource(t, "0037", "# Title\n\n小遠跑了。\n\n李小遠回來了。\n\n《千千闕歌》")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\nYuanzi ran.\n\nLittle Yuan returned.\n\n_A Thousand, Thousand Songs_")
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Pending findings: 0", false)
	put(t, "out/test/0037/en.md", "# Title\n\nYuanzi ran.\n\nYuanzi returned.\n\n_A Thousand_")
	out := turn(t, o, "validate")
	if !strings.Contains(out, "block 2: check 李小遠 → Little Yuan") ||
		!strings.Contains(out, "block 3: check 《千千闕歌》 → A Thousand, Thousand Songs") {
		t.Fatal(out)
	}
}

// TestPackage exports only verified pairs and keeps metadata out of the reader copy.
func TestPackage(t *testing.T) {
	o := fixture(t)
	run(t, o, "package", "no published", true)
	data, err := os.ReadFile("books/story/files.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	text := "---\ntitle: Thanks\nsource: https://example.org/note\n---\n\n# Thanks\n\nThank you.\n"
	put(t, "bazel-bin/books/story/0065/en.md", text)
	m["integrity"]["0065/en.md"] = digest([]byte(text))
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
	run(t, o, "package", "1 entries", false)
	got, err := os.ReadFile("out/test/result/en.md")
	if err != nil || string(got) != "# Thanks\n\nThank you.\n" {
		t.Fatalf("combined Markdown %s: %v", got, err)
	}
	o.TargetEPUB = "invalid.epub"
	put(t, o.TargetEPUB, "broken")
	run(t, o, "package", "invalid.epub", true)
	o.TargetEPUB = ""
	put(t, "bazel-bin/books/story/0065/en.md", "stale")
	run(t, o, "package", "digest", true)
}

// TestStaleSource refuses to accept a translated ad or to publish changed content.
func TestStaleSource(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# T W K A N\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "promotion", true)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "validate", "0037", false)
	put(t, "out/test/0037/ready.md", "unexpected edit")
	o.Entry, o.Limit, o.Writer = "0037", 1, "./writer"
	run(t, o, "publish", "needs validation", true)
	run(t, o, "status", "Next: 0037", false)
}

// TestNormalize verifies that only a reviewed source becomes the new base.
func TestNormalize(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	replaceSource(t, o.Entry, "# Chapter\n\n[Story · Author](https://example.org/c)\n\nRemember me.\n\n記住本站域名：ＴＷＫＡＮ．ＣＯＭ\n\nEnd.\n")
	run(t, o, "prepare", "normalize", true)
	run(t, o, "normalize", "0037", false)
	clean := "---\ntitle: \"Chapter\"\nauthor: \"Author\"\nsource: \"https://example.org/c\"\n---\n\n# Chapter\n\nRemember me.\n\nEnd.\n"
	path := "out/test/originals/0037/zh-Hant.md"
	b, err := os.ReadFile(path)
	if err != nil || string(b) != clean {
		t.Fatalf("preview %q: %v", b, err)
	}
	run(t, o, "prepare", "normalize", true)
	o.Writer = "./writer"
	o.Accept = true
	put(t, o.Writer, "#!/bin/sh\necho invalid\n")
	run(t, o, "normalize", "receipt", true)
	put(t, path, "unexpected edit")
	run(t, o, "normalize", "preview", true)
	put(t, path, clean)
	put(t, o.Writer, `#!/bin/sh
echo "path = \"books/$3\","
echo 'integrity = "`+digest(b)+`",'
`)
	run(t, o, "normalize", "Published 0037/zh-Hant.md", false)
	run(t, o, "prepare", "digest", true)
	put(t, "bazel-bin/books/story/0037/zh-Hant.md", clean)
	run(t, o, "prepare", "0037", false)
	base, err := os.ReadFile("out/test/0037/base")
	if err != nil || !bytes.Contains(base, []byte(digest(b))) {
		t.Fatalf("old base %s: %v", base, err)
	}
}

// replaceSource updates the fixture and its matching source pin.
func replaceSource(t *testing.T, id, text string) {
	t.Helper()
	replacePinned(t, id+"/zh-Hant.md", text)
}

// replacePinned gives the fixture a new materialized file and matching manifest.
func replacePinned(t *testing.T, key, text string) {
	t.Helper()
	put(t, "bazel-bin/books/story/"+key, text)
	raw, err := os.ReadFile("books/story/files.json")
	if err != nil {
		t.Fatal(err)
	}
	var pins manifest
	if err := json.Unmarshal(raw, &pins); err != nil {
		t.Fatal(err)
	}
	pins.Integrity[key] = digest([]byte(text))
	raw, err = json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
}

// TestFindings separates outstanding checks from questions and permits aliases.
func TestFindings(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan / Yuanzi | nickname |\n| 小林 | Lin | name |\n")
	replaceSource(t, "0037", "# Title\n\n小遠說：「我沒有三本書。」\n")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\nYuanzi said, “I don’t have three books.”")
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Pending findings: 0", false)
	put(t, "out/test/0037/en.md", "# Title\n\nLin said, “I have four books.”")
	for _, risk := range []string{"speaker", "negation", "number"} {
		run(t, o, "validate", risk, false)
	}
	run(t, o, "status", "Pending findings: 3", false)
	run(t, o, "status", "Open questions: 0", false)
	o.Accept = true
	if out := turn(t, o, "validate"); !strings.Contains(out, "Unchanged entry findings: 3") || strings.Contains(out, "Review block") {
		t.Fatal(out)
	}
	run(t, o, "status", "Pending findings: 0", false)
	put(t, "out/test/0037/en.md", "# Title\n\nYuanzi said he did not have three books.")
	o.Accept = false
	run(t, o, "validate", "dialogue", false)
}

// TestChangedFindings keeps changed diagnostics and a new draft visible on acceptance.
func TestChangedFindings(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nThe boy ran.\n\nHe had three books.")
	run(t, o, "validate", "Little Yuan", false)
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | nickname |\n")
	o.Accept = true
	run(t, o, "validate", "Yuanzi", false)
	o.Accept = false
	put(t, "out/test/0037/en.md", "# Story\n\nThe boy fled.\n\nHe had three books.")
	run(t, o, "validate", "Yuanzi", false)
	put(t, "out/test/0037/en.md", "# Story\n\nThe boy left.\n\nHe had three books.")
	o.Accept = true
	run(t, o, "validate", "Yuanzi", false)
}

// TestContext keeps legitimate inflections and quote continuation out of the review queue.
func TestContext(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 牌位 | ancestral tablet / tablet | object |\n")
	replaceSource(t, "0037", "# Title\n\n「我在讀第六本書，\n\n他有三個牌位。」\n")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Books\n\n“I’m reading the sixth book.\n\n“He has three tablets.”")
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Pending findings: 0", false)
}

// TestLegacyRevision resumes a prior reviewed snapshot when normalization already
// produced exactly the reference and translation now pinned.
func TestLegacyRevision(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	replaceSource(t, o.Entry, "---\ntitle: \"第37章\"\nsource: \"https://example.org/0037\"\n---\n\n# 第37章\n\n小遠跑了。\n\n他有3本書。\n")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "0037", false)
	base, err := os.ReadFile("out/test/0037/base")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(string(base), "\n")
	old := strings.Replace(string(base), parts[3], "previous-attribution-pin", 1)
	put(t, "out/test/0037/base", old)
	rev, err := os.ReadFile("out/test/0037/review")
	if err != nil {
		t.Fatal(err)
	}
	put(t, "out/test/0037/review", strings.Replace(string(rev), string(base), old, 1))
	ready, err := os.ReadFile("out/test/0037/ready.md")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("books/story/files.json")
	if err != nil {
		t.Fatal(err)
	}
	var pins manifest
	if err := json.Unmarshal(raw, &pins); err != nil {
		t.Fatal(err)
	}
	pins.Integrity["0037/en.md"] = digest(ready)
	raw, err = json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
	run(t, o, "prepare", "0037", false)
	replaceSource(t, "0037", "# A different title\n\nChanged.\n")
	run(t, o, "prepare", "stale workspace", true)
}

// TestNoticeBoundaries protects story dialogue, indentation and unknown metadata.
func TestNoticeBoundaries(t *testing.T) {
	for _, in := range []string{"---\ntitle: T\nseries: Volume\n---\n\n# T\n\nRemember me.【記住本站域名：TWKAN.COM】 He left.\n", "# T\n\n[Story · Writer](https://example.org/c)\n\n    indented\n\nRemember me. He left.\n"} {
		got, err := normalizeOriginal([]byte(in))
		if err != nil {
			t.Fatal(err)
		}
		s := string(got)
		if !strings.Contains(s, "Remember me. He left.") || strings.Contains(s, "TWKAN") || strings.Contains(in, "series:") && !strings.Contains(s, "series: Volume") || strings.Contains(in, "    indented") && !strings.Contains(s, "    indented") {
			t.Fatalf("damaged body %q", s)
		}
	}
	if _, err := normalizeOriginal([]byte("# T\n\nStory. Remember TWKAN.com Later.\n")); err == nil {
		t.Fatal("silently rewrote ambiguous inline promotion")
	}
}

// TestSpeakerAndPolarity catches quoted names mistaken for attribution and added negatives.
func TestSpeakerAndPolarity(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Title\n\n小遠說：「他會來。」\n")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\n“Little Yuan won’t come,” Lin said.")
	run(t, o, "validate", "speaker", false)
	run(t, o, "validate", "negation", false)
}

// TestAlternatingSpeakers keeps the opening attributions and unrelated risks actionable.
func TestAlternatingSpeakers(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan / Yuanzi | name |\n| 小林 | Lin | name |\n")
	replaceSource(t, "0037", "# Title\n\n小遠：「書呢？」\n\n小林：「什麼書？」\n\n小遠：「三本書。」\n\n小林說：「我沒有。」")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\n“Where are the books?”\n\n“What books?”\n\n“Four books.”\n\n\"I have them.\"")
	out := turn(t, o, "validate")
	if strings.Count(out, "check speaker") != 2 || !strings.Contains(out, "block 1: check speaker 小遠") ||
		!strings.Contains(out, "block 2: check speaker 小林") || strings.Contains(out, "Hint block") ||
		!strings.Contains(out, "block 3: number") || !strings.Contains(out, "block 4: check negation") {
		t.Fatal(out)
	}
	o.Hints = true
	out = turn(t, o, "validate")
	if !strings.Contains(out, "Hint block 3: alternating speaker 小遠") || !strings.Contains(out, "Hint block 4: alternating speaker 小林") {
		t.Fatal(out)
	}
	run(t, o, "status", "Pending findings: 4", false)
}

// TestAmbiguousSpeakers retains warnings when the text cannot establish a two-person exchange.
func TestAmbiguousSpeakers(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan / Yuanzi | name |\n| 小林 | Lin | name |\n| 小王 | Wang | name |\n| 遠子 | Yuanzi | nickname |\n")
	w := workflow{Options: o}
	const source = "# Title\n\n小遠說：「來嗎？」\n\n小林問：「去哪？」\n\n"
	const target = "# Title\n\nYuanzi asked, “Coming?”\n\nLin asked, “Where?”\n\n"
	const reply = "小遠：「去河邊。」"
	for _, tc := range []struct {
		// name describes the conversational cue under test.
		name string
		// src contains the original dialogue.
		src string
		// dst contains the corresponding translation.
		dst string
		// want identifies a required finding, or is empty for a clean exchange.
		want string
	}{
		{"routine", source + reply, target + "“The river.”", ""},
		{"wrong speaker", source + reply, target + "Lin said, “The river.”", "3: check speaker 小遠"},
		{"earlier conflict", source + reply, strings.Replace(target, "Yuanzi", "Wang", 1) + "“The river.”", "3: check speaker 小遠"},
		{"same person", strings.Replace(source, "小林", "遠子", 1) + reply, strings.Replace(target, "Lin", "Yuanzi", 1) + "“The river.”", "3: check speaker 小遠"},
		{"conflicting address", source + reply, strings.Replace(target, "Lin asked, “Where?", "“Lin, where?", 1) + "“The river.”", "3: check speaker 小遠"},
		{"quoted name", source + reply, target + "“Yuanzi, the river.”", "3: check speaker 小遠"},
		{"multiple quotes", source + reply, target + "“The river.” “Where?”", "3: check speaker 小遠"},
		{"lost speech", source + reply, target + "He meant the river.", "3: dialogue boundary changed"},
		{"repeated speaker", source + "小林：「去河邊？」", target + "“The river?”", "3: check speaker 小林"},
		{"new speaker", source + "小王：「去河邊。」", target + "“The river.”", "3: check speaker 小王"},
		{"third participant", source + reply + "\n\n小王：「好。」", target + "“The river.”\n\n“Fine.”", "3: check speaker 小遠"},
		{"interruption", source + "天黑了。\n\n" + reply, target + "Night fell.\n\n“The river.”", "4: check speaker 小遠"},
		{"unknown speaker", strings.Replace(source, "小林", "路人", 1) + reply, target + "“The river.”", "3: check speaker 小遠"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := w.assess([]byte(tc.src), []byte(tc.dst))
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" && len(got.issues) != 0 || !strings.Contains(strings.Join(got.issues, "\n"), tc.want) {
				t.Fatalf("findings %v, want %q", got.issues, tc.want)
			}
		})
	}
}

// TestDialogueClues distinguishes dropped attributions and collapsed written clues.
func TestDialogueClues(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 小林 | Lin | name |\n| 小王 | Wang | name |\n")
	w := workflow{Options: o}
	const source = "# Title\n\n小林：「知道嗎？」\n\n小王：「嗯。」\n\n小李：「他還不走？」\n\n小林：「誰知道呢。」"
	const target = "# Title\n\nLin asked, “Do you know?”\n\n“Mm.”\n\n“Why is he still here?” asked Li.\n\n"
	for _, tc := range []struct {
		// src contains a speaker change or a pair of written surnames.
		src string
		// dst preserves or loses the corresponding distinction.
		dst string
		// clue identifies the specific diagnostic to check.
		clue string
		// want indicates whether the diagnostic is needed.
		want bool
	}{
		{source, target + "“Who knows?”", "multiple speakers", true},
		{source, target + "“Who knows?” said Lin.", "multiple speakers", false},
		{strings.Replace(source, "小林：「誰", "小陳：「誰", 1), target + "“Who knows?”", "multiple speakers", true},
		{strings.Replace(source, "小李：「他", "小林：「他", 1), target + "“Who knows?”", "multiple speakers", false},
		{strings.Replace(source, "小王：「嗯", "小林不解地看向小李：「嗯", 1), target + "“Who knows?”", "multiple speakers", false},
		{strings.Replace(source, "小王：「嗯", "小林笑：「嗯", 1), target + "“Who knows?”", "multiple speakers", false},
		{strings.Replace(source, "小王：「嗯", "剛坐下的小林再次站起身回禮：「嗯", 1), target + "“Who knows?”", "multiple speakers", false},
		{strings.Replace(source, "小王：「嗯", "小王看向小林：「嗯", 1), target + "“Who knows?”", "multiple speakers", true},
		{strings.Replace(source, "小王：「嗯", "小林子：「嗯", 1), target + "“Who knows?”", "multiple speakers", true},
		{"# Title\n\n「姓虞？」\n\n「對，姓於。」", "# Title\n\n“Yu?”\n\n“Yes. Yu.”", "surname spelling", true},
		{"# Title\n\n「姓虞？」\n\n「對，姓虞。」", "# Title\n\n“Yu?”\n\n“Yes. Yu.”", "surname spelling", false},
		{"# Title\n\n「姓虞？」\n\n「不，姓李。」", "# Title\n\n“Yu?”\n\n“No. Li.”", "surname spelling", false},
	} {
		got, err := w.assess([]byte(tc.src), []byte(tc.dst))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.Join(got.issues, "\n"), tc.clue) != tc.want {
			t.Errorf("%s: expected %q present=%v, got %v", tc.dst, tc.clue, tc.want, got.issues)
		}
	}
}

// TestPublicationReview stops a newly flagged draft from losing findings on upload.
func TestPublicationReview(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "0037", false)
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | New preferred name |\n")
	o.Accept = false
	o.Batch = true
	run(t, o, "validate", "Yuanzi", false)
	run(t, o, "status", "Pending findings: 1", false)
	o.Entry, o.Limit, o.Writer = "0037", 1, "./writer"
	run(t, o, "publish", "pending findings", true)
}

// TestWrittenQuantities keeps common cardinal and ordinal renderings comparable.
func TestWrittenQuantities(t *testing.T) {
	for _, pair := range [][2]string{{"五十年", "fifty years"}, {"二十四卷", "the twenty-fourth volume"}, {"百米", "a hundred meters"}, {"第二天", "the next day"}, {"兩次", "twice"}, {"0點", "midnight"}} {
		if quantityChange(pair[0], pair[1], true) {
			t.Errorf("equivalent quantities %q", pair)
		}
	}
	if !quantityChange("五十年", "fifteen years", true) {
		t.Fatal("missed numerical change")
	}
}

// TestNarrativeContext retains the previous chapter across an author note.
func TestNarrativeContext(t *testing.T) {
	o := fixture(t)
	o.Work = ""
	o.Entry = "0065"
	replaceSource(t, "0038", "# 上架感言！\n\n謝謝。")
	run(t, o, "prepare", "Previous: bazel-bin/books/story/0038/en.md", false)
	run(t, o, "prepare", "Previous narrative: bazel-bin/books/story/0037/en.md", false)
	put(t, "out/translation/books/story/zh-Hant-en/notes.md", "- [ ] Question")
	run(t, o, "status", "Open questions: 1", false)
}

// TestNegativeIdioms keeps contextual alternatives out of the queue without excusing reversals.
func TestNegativeIdioms(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Title\n\n他沒有成功。\n\n我不去看了。\n\n他不敢置信。\n\n她沒有不愉快。\n\n沒有意外，他來了。")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\nHe failed.\n\nCount me out.\n\nHe stared in disbelief.\n\nFar from being unhappy, she beamed.\n\nSure enough, he came.")
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Pending findings: 0", false)
	put(t, "out/test/0037/en.md", "# Title\n\nHe succeeded.\n\nCount me in.\n\nHe believed it.\n\nShe was unhappy.\n\nIt was a surprise.")
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Pending findings: 5", false)
}

// TestUnexpectedTurn distinguishes a surprise from a separate negated clause.
func TestUnexpectedTurn(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Title\n\n沒想到碰到了你。\n\n沒想到他沒有去。")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\nFancy meeting you here.\n\nIt turned out he went.")
	run(t, o, "validate", "Review block 2: check negation", false)
	run(t, o, "status", "Pending findings: 1", false)
}

// TestScan preserves source text and locates defects before upload.
func TestScan(t *testing.T) {
	o := fixture(t)
	text := "# Chapter 32\n\nChapter 32\n\n7\n\n" + strings.Repeat("這外是是有沒許少", 10)
	replaceSource(t, "0037", text)
	replaceSource(t, "0038", text)
	for _, want := range []string{"repeated heading", "isolated", "substitution", "overlaps 0037", "Scanned: 3"} {
		run(t, o, "scan", want, false)
	}
}

// TestGlossaryVerbs checks phrases rather than unrelated stems.
func TestGlossaryVerbs(t *testing.T) {
	for _, line := range []string{"Walking the yin road.", "He walked the yin road.", "She walks the yin road."} {
		if !hasTerm(line, "walk the yin road") {
			t.Error(line)
		}
	}
	if hasTerm("He walked the other road.", "walk the yin road") {
		t.Fatal("different action")
	}
}

// TestGroupRepeatedPassages keeps a large overlap reviewable.
func TestGroupRepeatedPassages(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		var body strings.Builder
		for _, n := range []string{"one", "two", "three", "four", "five", "six"} {
			body.WriteString("\n\nHe took another look at page " + n + ".")
		}
		replaceSource(t, id, "# Original"+body.String())
		run(t, o, "prepare", id, false)
		put(t, "out/test/"+id+"/en.md", "# Title"+body.String())
		o.Accept = true
		run(t, o, "validate", id, false)
	}
	o.Batch = true
	o.Accept = false
	run(t, o, "validate", "blocks 1-6", false)
	run(t, o, "status", "Pending findings: 1", false)
}

// TestReplace requires the reviewed revision and preserves provenance on success.
func TestReplace(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	o.Input = "fix.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://other.example/37\n---\n\nRestored.\n")
	run(t, o, "replace", "Preview:", false)
	path := "out/test/originals/0037/zh-Hant.md"
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), "original_source: \"https://example.org/0037\"") || !strings.Contains(string(b), "https://other.example/37") {
		t.Fatalf("missing provenance: %s %v", b, err)
	}
	o.Writer = "./writer"
	o.Accept = true
	put(t, o.Writer, "#!/bin/sh\necho invalid\n")
	run(t, o, "replace", "receipt", true)
	replaceSource(t, o.Entry, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\nRevised.\n")
	run(t, o, "replace", "stale preview", true)
	o.Writer = ""
	o.Accept = false
	run(t, o, "replace", "Preview:", false)
	o.Writer = "./writer"
	o.Accept = true
	put(t, o.Writer, `#!/bin/sh
echo "path = \"books/$3\","
echo 'integrity = "`+digest(b)+`",'
`)
	run(t, o, "replace", "Published 0037", false)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("preview not retired")
	}
}

// TestPreflight checks the final preview before starting the first upload.
func TestPreflight(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		replaceSource(t, id, "# Heading\n\n[Story · Author](https://example.org/c)\n\nHeading\n\nBody.")
	}
	run(t, o, "normalize", "repeated heading", false)
	b, err := os.ReadFile("out/test/originals/0037/zh-Hant.md")
	if err != nil || strings.Contains(string(b), "\n\nHeading\n") {
		t.Fatalf("unremoved echo: %s %v", b, err)
	}
	put(t, "out/test/originals/0038/zh-Hant.md", "tampered")
	o.Accept = true
	o.Writer = "./writer"
	put(t, o.Writer, "#!/bin/sh\ntouch called\n")
	run(t, o, "normalize", "preview differs", true)
	if _, err := os.Stat("called"); !os.IsNotExist(err) {
		t.Fatal("writer ran before preflight")
	}
}

// TestReadingCopies excludes only confirmed duplicates and retains the archival pairs.
func TestReadingCopies(t *testing.T) {
	o := fixture(t)
	raw, err := os.ReadFile("books/story/files.json")
	if err != nil {
		t.Fatal(err)
	}
	var pins manifest
	if err := json.Unmarshal(raw, &pins); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"0037", "0038"} {
		key := id + "/en.md"
		body := "# Chapter 37\n\nEntry " + id + "."
		put(t, "bazel-bin/books/story/"+key, body)
		pins.Integrity[key] = digest([]byte(body))
	}
	raw, err = json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(raw))
	o.Duplicates = "duplicates.json"
	put(t, o.Duplicates, `{"0037":"0038"}`)
	run(t, o, "package", "invalid duplicate", true)
	put(t, o.Duplicates, `{"0038":"0037"}`)
	run(t, o, "status", "Archive words: 4", false)
	run(t, o, "status", "Reading words: 2", false)
	run(t, o, "package", "Packaged 2", false)
	got, err := os.ReadFile("out/test/result/en.md")
	if err != nil || string(got) != "# Chapter 37\n\nEntry 0037.\n" {
		t.Fatalf("reading order %s %v", got, err)
	}
	z, err := zip.OpenReader("out/test/result/chapters.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 4 || z.File[3].Name != "0038/en.md" {
		t.Fatal("missing archived pair")
	}
}

// TestApprovalSnapshot rejects approval of a draft the reader has not seen.
func TestApprovalSnapshot(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "0037", false)
	run(t, o, "status", "Awaiting bilingual review: 0037", false)
	key := approve(t, o, o.Entry)
	put(t, "out/test/0037/en.md", "# Chapter 37\n\nLittle Yuan ran away.\n\nHe had 3 books.")
	run(t, o, "validate", "0037", false)
	o.Approve = key
	run(t, o, "review", "stale", true)
	run(t, o, "status", "Awaiting bilingual review: 0037", false)
	approve(t, o, o.Entry)
	put(t, "out/test/0037/source.md", "# Wrong\n\nChanged")
	run(t, o, "review", "validation", true)
}

// TestNoteMetadata locates the last narrative across arbitrary note headings.
func TestNoteMetadata(t *testing.T) {
	for _, title := range []string{"求月票!", "抱歉，請假睡覺。"} {
		o := fixture(t)
		replaceSource(t, "0038", "---\ntitle: "+title+"\nkind: author-note\n---\n\n謝謝。")
		o.Entry = "0065"
		run(t, o, "prepare", "Previous narrative: bazel-bin/books/story/0037/en.md", false)
	}
}

// TestPairRevision keeps both prior pins when the second receipt fails.
func TestPairRevision(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	raw, err := os.ReadFile("books/story/files.json")
	if err != nil {
		t.Fatal(err)
	}
	var pins manifest
	if err := json.Unmarshal(raw, &pins); err != nil {
		t.Fatal(err)
	}
	old := "# Story\n\nLittle Yuan ran.\n\nHe had 3 books."
	put(t, "bazel-bin/books/story/0037/en.md", old)
	pins.Integrity["0037/en.md"] = digest([]byte(old))
	before, err := json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	put(t, "books/story/files.json", string(before))
	o.Input = "fix.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠跑了。")
	run(t, o, "prepare", "0037", false)
	o.Input = ""
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.")
	o.Accept = true
	run(t, o, "validate", "1 blocks", false)
	approve(t, o, o.Entry)
	flag := o
	flag.Request = sampleToken(t, turn(t, o, "sample"))
	flag.Findings = []string{"1=Check this revision"}
	run(t, flag, "sample", "manual review", true)
	o.Writer = "./writer"
	source, err := os.ReadFile("out/test/0037/source.md")
	if err != nil {
		t.Fatal(err)
	}
	stamp, err := os.ReadFile("out/test/0037/correction")
	if err != nil {
		t.Fatal(err)
	}
	put(t, "out/test/0037/correction", "stale")
	run(t, o, "publish", "needs validation", true)
	put(t, "out/test/0037/correction", string(stamp))
	en, err := os.ReadFile("out/test/0037/ready.md")
	if err != nil {
		t.Fatal(err)
	}
	writer := `#!/bin/sh
echo "path = \"books/$3\","
case "$3" in
  */zh-Hant.md) echo 'integrity = "` + digest(source) + `",';;
  */en.md) echo 'integrity = "broken",';;
esac
`
	put(t, o.Writer, writer)
	run(t, o, "publish", "receipt", true)
	current, err := os.ReadFile("books/story/files.json")
	if err != nil || !bytes.Equal(current, before) {
		t.Fatalf("partially published pair %s: %v", current, err)
	}
	put(t, o.Writer, strings.Replace(writer, "broken", digest(en), 1))
	run(t, o, "publish", "Uploaded: 1", false)
	current, err = os.ReadFile("books/story/files.json")
	if err != nil || !bytes.Contains(current, []byte(digest(source))) || !bytes.Contains(current, []byte(digest(en))) {
		t.Fatalf("missing edited pair %s: %v", current, err)
	}
}

// TestScanFragments keeps ordinary acronyms inside prose out of the report.
func TestScanFragments(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Title\n\n「PSA。」\n\nCasnd\n\nCulsiGa\n\nCinsRa\n\nCNSGA . 「不能休息。」\n\n」++\n\n7?")
	run(t, o, "scan", "Latin fragments at 2-5", false)
	run(t, o, "scan", "digits or punctuation at 6-7", false)
	run(t, o, "prepare", "Latin fragments at 2-5", false)
	put(t, "out/test/0037/en.md", "# Story\n\n“PSA.”\n\n…\n\n…\n\n…\n\n“No.”\n\n“…”\n\n“Hmm?”")
	run(t, o, "validate", "Review block 2: possible OCR fragment", false)
	run(t, o, "validate", "Review block 6: possible OCR fragment", false)
}

// TestEmbeddedTerms distinguishes ordinary words from real terms in the same paragraph.
func TestEmbeddedTerms(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 正道 | Zhengdao | name |\n| 鼎 | ding | vessel |\n| 朱陽 | Zhu Yang | name |")
	replaceSource(t, "0037", "# Title\n\n糾正道：「不。」\n\n鼎鼎大名\n\n「朱陽回來了？」他問：「真的？」\n\n鼎鼎大名的鼎\n\n糾正道：「好。」正道說：「是。」")
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Title\n\n“No,” he corrected.\n\nFamous.\n\n“Zhu Yang came back?” he asked. “Really?”\n\nFamous.\n\n“OK.” “Yes.”")
	run(t, o, "validate", "Review block 4: check 鼎", false)
	run(t, o, "validate", "Review block 5: check speaker 正道", false)
	run(t, o, "status", "Pending findings: 2", false)
}

// TestLocalPipeline exercises the handoff without publishing a source ahead of its translation.
func TestLocalPipeline(t *testing.T) {
	o := fixture(t)
	o.Start = 1
	o.Entry, o.Input = "0037", "fix.md"
	replaceSource(t, o.Entry, "# 第37章\n\n[Story · Author](https://example.org/c)\n\n第37章\n\n舊。")
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/c\n---\n\n小遠跑了。\n\n他有3本書。")
	run(t, o, "prepare", "0037", false)
	o.Input = ""
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.")
	run(t, o, "compare", "1/2", false)
	run(t, o, "review", "validation", true)
	run(t, o, "validate", "block count", true)
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "2 blocks", false)
	o.Approve = approve(t, o, o.Entry)
	o.Input = "fix.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/c\n---\n\n小遠跑了！\n\n他有3本書。")
	run(t, o, "prepare", "0037", false)
	o.Input = ""
	run(t, o, "review", "validation", true)
	run(t, o, "validate", "2 blocks", false)
	run(t, o, "review", "stale fingerprint", true)
	approve(t, o, o.Entry)
	o.Entry, o.Approve = "", ""
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0038/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "validate", "2 blocks", false)
	approve(t, o, "0038")
	o.Batch = true
	run(t, o, "validate", "Checked: 2", false)
	o.Entry, o.Limit = "0037", 1
	o.Writer = "./writer"
	writer := `#!/bin/sh
echo "path = \"books/$3\","
case "$3" in
`
	for _, spec := range []struct{ lang, file string }{{"zh-Hant", "source.md"}, {"en", "ready.md"}} {
		data, err := os.ReadFile("out/test/0037/" + spec.file)
		if err != nil {
			t.Fatal(err)
		}
		writer += "*/" + spec.lang + ".md) echo 'integrity = \"" + digest(data) + "\",';;\n"
	}
	put(t, o.Writer, writer+"esac\n")
	run(t, o, "publish", "Uploaded: 1", false)
	other, err := os.ReadFile("out/test/0038/ready.md")
	if err != nil {
		t.Fatal(err)
	}
	put(t, o.Writer, `#!/bin/sh
echo "path = \"books/$3\","
echo 'integrity = "'`+digest(other)+`'",'
`)
	o.Limit = 2
	run(t, o, "publish", "Published 0038", false)
	data, err := os.ReadFile("books/story/files.json")
	source, readErr := os.ReadFile("out/test/0037/source.md")
	if err != nil || readErr != nil || !bytes.Contains(data, []byte(digest(source))) {
		t.Fatalf("missing source pin: %v %v", err, readErr)
	}
}

// TestConcordance finds either language, merges overlapping context and marks
// the searchable prefix of a partial draft without advancing the review.
func TestConcordance(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Old\n\n甲。\n\n船。\n\n大夫。\n\n他。\n\n有客。\n\n她。\n\n夜。")
	replacePinned(t, "0037/en.md", "# Old\n\nOne.\n\nBoat.\n\nDoctor.\n\nHe.\n\nMr. Wu.\n\nShe.\n\nNight.")
	o.Entry, o.Partial = "0038", true
	turn(t, o, "prepare")
	put(t, "out/test/0038/en.md", "# New\n\nMR. Wu ran.")
	turn(t, o, "submit")
	o.Entry, o.Limit, o.Terms = "0037", 2, []string{"大夫", "mr. wu", "MR. WU"}
	pins := groupFile(t, "books/story/files.json")
	want := `0037 (published)
 [2] 船。
     Boat.
*[3] 大夫。
     Doctor.
 [4] 他。
     He.
*[5] 有客。
     Mr. Wu.
 [6] 她。
     She.
0038 (draft 1/2)
*[1] 小遠跑了。
     MR. Wu ran.
Matches: 3 in 2 entries
`
	if got := turn(t, o, "concordance"); got != want {
		t.Fatal(got)
	}
	o.Entry, o.Limit, o.Terms = "0038", 1, []string{"Mr.*Wu", "他有"}
	run(t, o, "concordance", "0038 (draft 1/2)\nMatches: 0 in 1 entry", false)
	if groupFile(t, "books/story/files.json") != pins {
		t.Fatal("search changed pins")
	}
	for _, file := range []string{"reader.displayed", "reader.checkpoint", "review", "bilingual.review"} {
		if _, err := os.Stat("out/test/0038/" + file); !os.IsNotExist(err) {
			t.Fatalf("unexpected %s after search: %v", file, err)
		}
	}
}

// TestConcordanceRevision requires a current translation of the frozen source
// even when a prior published pair or an older approval is still available.
func TestConcordanceRevision(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit, o.Terms = "0037", 1, []string{"小遠"}
	replacePinned(t, "0037/en.md", "# Run\n\nThe boy ran.\n\nHe had three books.")
	turn(t, o, "prepare")
	put(t, "out/test/0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	turn(t, o, "validate")
	run(t, o, "concordance", "0037 (validated)\n*[1] 小遠跑了。\n     Little Yuan ran.", false)
	key := approve(t, o, o.Entry)
	run(t, o, "concordance", "0037 (approved)\n*[1] 小遠跑了。\n     Little Yuan ran.", false)
	if groupFile(t, "out/test/0037/bilingual.review") != key {
		t.Fatal("search changed approval")
	}
	put(t, "out/test/0037/en.md", "# Run\n\nLittle Yuan fled.\n\nHe had 3 books.")
	run(t, o, "concordance", "submit", true)
	turn(t, o, "submit")
	run(t, o, "concordance", "0037 (draft 2/2)\n*[1] 小遠跑了。\n     Little Yuan fled.", false)
	put(t, "out/test/0037/source.md", "# Stale\n\nChanged.")
	run(t, o, "concordance", "changed reference", true)
}

// TestConcordanceBounds rejects implicit ranges, empty terms and untrusted pins.
func TestConcordanceBounds(t *testing.T) {
	o := fixture(t)
	o.Limit, o.Terms = 1, []string{"absent"}
	run(t, o, "concordance", "--entry", true)
	o.Entry, o.Limit = "0037", 0
	run(t, o, "concordance", "--limit", true)
	o.Limit, o.Terms = 1, nil
	run(t, o, "concordance", "--term", true)
	o.Terms = []string{"absent", " "}
	run(t, o, "concordance", "--term", true)
	o.Terms = []string{"absent"}
	o.Limit = 4
	run(t, o, "concordance", "only 3 entries", true)
	o.Limit = 1
	replacePinned(t, "0037/en.md", "# Run\n\nLittle Yuan ran.")
	run(t, o, "concordance", "block count", true)
	put(t, "bazel-bin/books/story/0037/en.md", "stale")
	run(t, o, "concordance", "digest mismatch", true)
	put(t, "bazel-bin/books/story/0037/zh-Hant.md", "changed source")
	run(t, o, "concordance", "zh-Hant.md", true)
}

// TestCompare checks a live draft without accepting a partial translation.
func TestCompare(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	o.Entry = "0037"
	o.Start = 1
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.")
	run(t, o, "compare", "Little Yuan ran.", false)
	run(t, o, "status", "Prepared locally: 0037", false)
	o.Start, o.Limit = 2, 1
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "compare", "[2] 他有3本書。", false)
	run(t, o, "review", "validation", true)
	put(t, "out/test/0037/source.md", "# Wrong\n\nChanged")
	run(t, o, "compare", "changed reference", true)
}

// TestComparisonContinuity detects edits to already read prose across appends.
func TestComparisonContinuity(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Start, o.Limit = "0037", 1, 1
	run(t, o, "prepare", "0037", false)
	const draft = "out/test/0037/en.md"
	const first = "# Story\n\nLittle Yuan ran."
	put(t, draft, first)
	readKey := func(marker string) string {
		t.Helper()
		var output bytes.Buffer
		if err := Run(t.Context(), &output, "compare", o); err != nil {
			t.Fatal(err)
		}
		_, rest, ok := strings.Cut(output.String(), marker)
		if !ok {
			t.Fatal(output.String())
		}
		key, _, _ := strings.Cut(rest, "\n")
		return key
	}
	prefix := readKey("Through 1: ")
	put(t, draft, first+"\n\nHe had 3 books.")
	o.Start = 2
	if readKey("Through 1: ") != prefix {
		t.Fatal("append changed prefix")
	}
	full := readKey("Through 2: ")
	o.Accept = true
	run(t, o, "validate", "2 blocks", false)
	run(t, o, "review", "Through 2: "+full, false)
	put(t, draft, "# Story\n\nLittle Yuan walked.\n\nHe had 3 books.")
	if readKey("Through 1: ") == prefix {
		t.Fatal("missed edit before start")
	}
}

// TestPrepareAhead points past a corrected author note before any drafts exist.
func TestPrepareAhead(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	o.Entry, o.Input = "0038", "note.md"
	put(t, o.Input, "---\ntitle: 第37章\nkind: author-note\nsource: https://example.org/0038\n---\n\n謝謝。")
	run(t, o, "prepare", "0038", false)
	o.Entry, o.Input = "0065", ""
	run(t, o, "prepare", "Previous narrative: out/test/0037/ready.md", false)
	o.Entry = "0038"
	run(t, o, "prepare", "preserve staged correction", true)
}

// TestRestagedFindings keeps identical diagnostics visible on a new local source.
func TestRestagedFindings(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had four books.")
	o.Accept = true
	run(t, o, "validate", "number", false)
	o.Accept = false
	o.Input = "correction.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠跑了。\n\n他有5本書。")
	run(t, o, "prepare", "0037", false)
	o.Input = ""
	run(t, o, "status", "Drafts needing validation: 1", false)
	run(t, o, "validate", "number", false)
	run(t, o, "status", "Pending findings: 1", false)
}

// TestCompareWait waits for the first unread block, even when chunk sizes vary.
func TestCompareWait(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Start, o.Limit = "0037", 1, 180
	run(t, o, "prepare", "0037", false)
	o.Wait = time.Millisecond
	run(t, o, "compare", "deadline exceeded", true)
	const path = "out/test/0037/en.md"
	put(t, path, "# Story\n\nLittle Yuan ran.")
	o.Wait = time.Second
	run(t, o, "compare", "Through 1:", false)
	o.Start, o.Wait = 2, time.Millisecond
	run(t, o, "compare", "deadline exceeded", true)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	o.Wait = time.Millisecond
	var b bytes.Buffer
	if err := Run(ctx, &b, "compare", o); !errors.Is(err, context.Canceled) || b.Len() != 0 {
		t.Fatalf("canceled comparison: %v %q", err, b.String())
	}
	put(t, path, "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "compare", "Through 2:", false)
	o.Start = 3
	run(t, o, "compare", "past the source", true)
	o.Wait = -time.Second
	run(t, o, "compare", "negative", true)
}

// TestPunctuatedTerms preserves internal punctuation without accepting a longer name.
func TestPunctuatedTerms(t *testing.T) {
	for _, line := range []string{"“Min’an.”", "Min’an’s arch", "Outside Min’an, near the road."} {
		if !hasTerm(line, "Min’an") {
			t.Errorf("missed town in %q", line)
		}
	}
	for _, line := range []string{"XMin’an", "Min’ang", "Min, an old friend"} {
		if hasTerm(line, "Min’an") {
			t.Errorf("incorrect town in %q", line)
		}
	}
}

// TestStandaloneAd keeps dialogue containing the same words as a site insertion.
func TestStandaloneAd(t *testing.T) {
	const before = "# Story\n\n他問：「原文在看！」\n\n"
	const after = "原文在看！這是對話。\n"
	raw := []byte(before + "原文在看！\n\n" + after)
	got, err := normalizeOriginal(raw)
	if err != nil || string(got) != before+after {
		t.Fatalf("normalized %q: %v", got, err)
	}
	if !promotion("原文在看！") || promotion(before+after) {
		t.Fatal("expected only the standalone site notice to trigger a warning")
	}
}

// TestReviewCheckpoint resumes an explicit read across an edit and an append.
func TestReviewCheckpoint(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Start, o.Limit = "0037", 1, 4
	replaceSource(t, o.Entry, "---\ntitle: T\nsource: https://example.org/0037\n---\n\n甲\n\n乙\n\n丙\n\n丁\n\n戊\n\n己")
	run(t, o, "prepare", "0037", false)
	const path = "out/test/0037/en.md"
	const first = "# Story\n\nOne\n\nTwo\n\nThree\n\nFour"
	put(t, path, first)
	var output bytes.Buffer
	if err := Run(t.Context(), &output, "compare", o); err != nil {
		t.Fatal(err)
	}
	_, key, found := strings.Cut(output.String(), "Through 4: ")
	if !found {
		t.Fatal(output.String())
	}
	o.Resume = true
	run(t, o, "compare", "checkpoint", true)
	o.Resume, o.Checkpoint = false, "Through 4: "+strings.TrimSpace(key)
	put(t, path, first+"\n\nFive")
	run(t, o, "compare", "Saved", false)
	put(t, path, strings.Replace(first, "Two", "Second", 1)+"\n\nFive\n\nSix")
	run(t, o, "compare", "mismatch", true)
	o.Checkpoint, o.Resume, o.Limit = "", true, 1
	for range 2 {
		output.Reset()
		if err := Run(t.Context(), &output, "compare", o); err != nil {
			t.Fatal(err)
		}
		got := output.String()
		for _, want := range []string{"[1]", "[2]", "Second", "[3]", "[5]", "Through 5:"} {
			if !strings.Contains(got, want) {
				t.Fatalf("missing %q in %s", want, got)
			}
		}
		if strings.Contains(got, "[4]") || strings.Contains(got, "[6]") {
			t.Fatal(got)
		}
	}
	run(t, o, "review", "validation", true)
	put(t, path, first)
	o.Wait = time.Millisecond
	run(t, o, "compare", "deadline exceeded", true)
	put(t, path, "# Story\n\nOne\n\n2\n\n3\n\nFour")
	o.Wait = time.Second
	output.Reset()
	if err := Run(t.Context(), &output, "compare", o); err != nil {
		t.Fatal(err)
	}
	for _, mark := range []string{"[1]", "Changed [2]", "Changed [3]", "[4]", "Through 4:"} {
		if strings.Count(output.String(), mark) != 1 {
			t.Fatalf("expected one %q in %s", mark, output.String())
		}
	}
	o.Wait = 0
	put(t, path, "# Story\n\nOne")
	run(t, o, "compare", "shorter", true)
	put(t, path, strings.Replace(first, "Story", "New title", 1))
	run(t, o, "compare", "checkpoint", true)
	put(t, path, first)
	o.Input = "repair.md"
	put(t, o.Input, "---\ntitle: T\nsource: https://example.org/0037\n---\n\n甲！\n\n乙\n\n丙\n\n丁\n\n戊\n\n己")
	run(t, o, "prepare", "0037", false)
	run(t, o, "compare", "checkpoint", true)
}

// TestOptionalHints leaves actionable findings visible in the concise output.
func TestOptionalHints(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nHe ran.\n\nHe had four books.")
	var b bytes.Buffer
	if err := Run(t.Context(), &b, "validate", o); err != nil || strings.Contains(b.String(), "Hint block") || !strings.Contains(b.String(), "number") {
		t.Fatalf("concise diagnostics: %v %s", err, b.String())
	}
	o.Hints = true
	run(t, o, "validate", "Hint block 1", false)
}

// TestOrderedHandoff exercises the independent roles with a partial read and a correction.
func TestOrderedHandoff(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/notes.md", "continuity")
	o.Role = "translator"
	run(t, o, "next", "Little Yuan", false)
	run(t, o, "next", "continuity", false)
	const file = "out/test/0037/en.md"
	put(t, file, "# Run\n\nLittle Yuan ran.")
	run(t, o, "submit", "block", true)
	o.Role = "reviewer"
	var out bytes.Buffer
	if err := Run(t.Context(), &out, "next", o); err != nil {
		t.Fatal(err)
	}
	_, key, _ := strings.Cut(out.String(), "Through 1: ")
	o.Checkpoint = "Through 1: " + strings.TrimSpace(key)
	o.Wait = time.Millisecond
	run(t, o, "next", "deadline", true)
	o.Wait = 0
	o.Checkpoint = ""
	put(t, file, "# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "submit", "Submitted", false)
	o.Role = "uploader"
	run(t, o, "next", "Validated", false)
	o.Role = "reviewer"
	out.Reset()
	if err := Run(t.Context(), &out, "next", o); err != nil {
		t.Fatal(err)
	}
	_, key, _ = strings.Cut(out.String(), "Through 2: ")
	o.Checkpoint = "Through 2: " + strings.TrimSpace(key)
	out.Reset()
	if err := Run(t.Context(), &out, "next", o); err != nil {
		t.Fatal(err)
	}
	_, fp, _ := strings.Cut(out.String(), "Fingerprint: ")
	o.Checkpoint = ""
	o.Request = strings.TrimSpace(fp)
	o.Findings = []string{"3=wrong"}
	run(t, o, "review", "block", true)
	o.Findings = []string{"1=Use sprinted"}
	run(t, o, "review", "Requested", false)
	o.Approve, o.Request, o.Findings = o.Request, "", nil
	run(t, o, "review", "corrections", true)
	o.Approve = ""
	o.Role = "translator"
	run(t, o, "next", "Use sprinted", false)
	put(t, file, "# Run\n\nLittle Yuan sprinted.\n\nHe had 3 books.")
	run(t, o, "submit", "Submitted", false)
	o.Role = "uploader"
	run(t, o, "next", "Validated", false)
	o.Role = "reviewer"
	run(t, o, "next", "Changed [1]", false)
	out.Reset()
	if err := Run(t.Context(), &out, "review", o); err != nil {
		t.Fatal(err)
	}
	_, fp, _ = strings.Cut(out.String(), "Fingerprint: ")
	o.Approve = strings.TrimSpace(fp)
	run(t, o, "review", "checkpoint", true)
	o.FullRead = true
	run(t, o, "review", "Approved", false)
	run(t, o, "stats", "0037", false)
}

// TestSubmissionGuard refuses changed bytes and leaves language findings pending.
func TestSubmissionGuard(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	const file = "out/test/0037/en.md"
	put(t, file, "# Run\n\nHe ran.\n\nHe had four books.")
	run(t, o, "submit", "Submitted", false)
	o.Role = "uploader"
	run(t, o, "next", "number changed", false)
	run(t, o, "review", "validation", true)
	put(t, file, "# Run\n\nHe ran away.\n\nHe had four books.")
	run(t, o, "next", "No work", false)
}

// TestRepairScope prevents opting into local review for implicit or grouped inputs.
func TestRepairScope(t *testing.T) {
	o := fixture(t)
	o.LocalRepair = true
	run(t, o, "prepare", "--local-repair requires", true)
	o.Entry = "0037"
	run(t, o, "prepare", "--local-repair requires", true)
	o.Stage, o.Input, o.Limit = true, "edits", 1
	run(t, o, "prepare", "--local-repair requires", true)
	if _, err := os.Stat("out/test/0037"); !os.IsNotExist(err) {
		t.Fatal("invalid repair arguments must not stage anything")
	}
}

// TestZeroCorrections distinguishes a measured zero from a lost history on retry.
func TestZeroCorrections(t *testing.T) {
	for _, mode := range []string{"single", "group"} {
		t.Run(mode, func(t *testing.T) {
			o := fixture(t)
			o.Entry, o.Limit, o.Stage = "0037", 1, mode == "group"
			run(t, o, "prepare", "0037", false)
			o.Stage = false
			put(t, "out/test/0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
			turn(t, o, "submit")
			o.Accept = true
			turn(t, o, "validate")
			approve(t, o, o.Entry)
			run(t, o, "stats", "correction_requests=0 requested_positions=0 edited_positions=0 requested_titles=0 edited_titles=0 entries_with_history=1/1", false)
			const path = "out/test/0037/corrections"
			header, _, _ := strings.Cut(groupFile(t, path), "{")
			put(t, path, header+`{"edits":[],"history":{}}`)
			run(t, o, "stats", "correction_requests=unavailable", false)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			o.Accept, o.Stage = false, mode == "group"
			run(t, o, "prepare", "0037", false)
			run(t, o, "stats", "correction_requests=unavailable", false)
		})
	}
}

// TestStagedCorrectionCounts keeps measured zeros separate from pending feedback.
func TestStagedCorrectionCounts(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit, o.Stage = "0037", 2, true
	run(t, o, "prepare", "2 new", false)
	later := o
	later.Stage, later.Entry = false, "0038"
	put(t, "out/test/0038/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	run(t, later, "submit", "Submitted", false)
	later.Role = "reviewer"
	later.Checkpoint = lastThrough(t, turn(t, later, "next"))
	later.Findings = []string{"1=Use sprinted"}
	run(t, later, "next", "Requested corrections", false)
	run(t, o, "prepare", "0 new", false)
	later.Role, later.Checkpoint, later.Findings = "translator", "", nil
	run(t, later, "next", "1=Use sprinted", false)
	run(t, o, "stats", "correction_requests=1 requested_positions=1 edited_positions=0", false)
	run(t, o, "stats", "entries_with_history=1/2", false)
}

// TestRepairedCorrectionCounts keeps retired findings separate from the new queue.
func TestRepairedCorrectionCounts(t *testing.T) {
	o := reviewQueue(t, "0037")
	request := func(finding string) {
		t.Helper()
		reader := o
		reader.Entry, reader.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
		reader.Findings = []string{finding}
		run(t, reader, "review", "Requested corrections", false)
	}
	request("1=Use the name")
	put(t, "out/test/0037/en.md", "# Afterword\n\nLittle Yuan ran.\n\nHe had three books.")
	repair := o
	repair.Entry, repair.Input, repair.Next = "0037", "repair.md", false
	put(t, repair.Input, strings.Replace(groupFile(t, "out/test/0037/source.md"), "跑", "走", 1))
	run(t, repair, "prepare", "0037", false)
	run(t, repair, "prepare", "0037", false)
	request("1=Use walked")
	o.Next, o.Entry, o.Role, o.Limit = false, "0037", "translator", 1
	run(t, o, "next", "1=Use walked", false)
	stats := turn(t, o, "stats")
	if strings.Count(stats, "0037 superseded corrections revision=") != 1 ||
		!strings.Contains(stats, "0037 superseded corrections revision=1 requests=1") ||
		!strings.Contains(stats, "0037 corrections requests=2 retries=0") ||
		!strings.Contains(stats, "correction_requests=2 requested_positions=1 edited_positions=1") {
		t.Fatal(stats)
	}
}

// TestCorrectionCounts separates retried requests, revised paragraphs and title edits.
func TestCorrectionCounts(t *testing.T) {
	o := reviewQueue(t, "0037", "0038")
	o.Next, o.Role, o.Limit, o.Entry = false, "reviewer", 2, "0037"
	report := o
	request := func(findings ...string) Options {
		t.Helper()
		reader := o
		reader.Checkpoint = lastThrough(t, turn(t, reader, "next"))
		reader.Findings = findings
		run(t, reader, "next", "Requested corrections", false)
		return reader
	}
	retry := request("1=Use the name", "0=Use a shorter title")
	run(t, retry, "next", "Requested corrections", false)
	run(t, report, "stats", "correction_requests=2 requested_positions=1 edited_positions=0", false)
	put(t, "out/test/0037/en.md", "# Afterword\n\nLittle Yuan ran.\n\nHe had three books.")
	request("1=Use sprinted")
	o.Entry = "0038"
	request("1=Use sprinted")
	put(t, "out/test/0037/en.md", "# Note\n\nLittle Yuan sprinted.\n\nHe had three books.")
	put(t, "out/test/0038/en.md", "# Run\n\nLittle Yuan sprinted.\n\nHe had three books.")
	run(t, report, "stats", "correction_requests=4 requested_positions=2 edited_positions=2 requested_titles=1 edited_titles=1 entries_with_history=2/2", false)

	o.Input = "repair.md"
	put(t, o.Input, strings.Replace(groupFile(t, "out/test/0038/source.md"), "跑", "走", 1))
	run(t, o, "prepare", "0038", false)
	run(t, report, "stats", "correction_requests=4 requested_positions=2 edited_positions=2 requested_titles=1 edited_titles=1 entries_with_history=2/2 correction_retries=2", false)
}

// TestLegacyCorrections retains pending findings without inventing their history.
func TestLegacyCorrections(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Next, o.Entry, o.Limit = false, "0037", 1
	const dir = "out/test/0037/"
	legacy, err := json.Marshal([]edit{{Block: 1, Digest: digest([]byte("The boy ran.")), Finding: "1=Use the name"}})
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir+"corrections", groupFile(t, dir+"base")+digest([]byte(groupFile(t, dir+"source.md")))+"\n"+string(legacy))
	reader := o
	reader.Limit, reader.Role = 2, "reviewer"
	reader.Checkpoint = lastThrough(t, turn(t, reader, "next"))
	reader.Findings = []string{"2=Prefer digits"}
	run(t, reader, "next", "Requested corrections", false)
	o.Role = "translator"
	run(t, o, "next", "1=Use the name", false)
	run(t, o, "next", "2=Prefer digits", false)
	run(t, o, "stats", "correction_requests=unavailable", false)
}

// TestHandoffIntervals excludes preparation, final review and delivery from translation.
func TestHandoffIntervals(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Limit = "0037", "translator", 1
	run(t, o, "prepare", "0037", false)
	o.At = cursor(t, turn(t, o, "next"))
	start := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	put(t, "out/test/0037/drafting.start", o.At+"\n"+start.Format(time.RFC3339))
	o.Chunk = strings.NewReader("# Run\n\nLittle Yuan ran.")
	o.At = cursor(t, turn(t, o, "advance"))
	o.Chunk = strings.NewReader("He had three books.")
	run(t, o, "advance", "Submitted", false)
	o.Role, o.At, o.Chunk, o.Accept = "", "", nil, true
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	for file, seconds := range map[string]int{"first.submission": 80, "bilingual.review": 98} {
		stamp := start.Add(time.Duration(seconds) * time.Second)
		if err := os.Chtimes("out/test/0037/"+file, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	run(t, o, "stats", "Approval to selected end: unavailable", false)
	o.StartTime = start.Add(-20 * time.Second).Format(time.RFC3339)
	o.EndTime = start.Add(3 * time.Minute).Format(time.RFC3339)
	report := turn(t, o, "stats")
	for _, wanted := range []string{"Translation to last initial submission: 1m20s", "Final review wait: 18s", "Approval to selected end: 1m22s", "Selected span: 3m20s"} {
		if !strings.Contains(report, wanted) {
			t.Fatalf("missing %q in %s", wanted, report)
		}
	}
	o.EndTime = start.Add(time.Minute).Format(time.RFC3339)
	run(t, o, "stats", "Approval to selected end: unavailable", false)
	if err := os.Remove("out/test/0037/bilingual.review"); err != nil {
		t.Fatal(err)
	}
	run(t, o, "stats", "Translation to last initial submission: 1m20s", false)
	if err := os.Remove("out/test/0037/drafting"); err != nil {
		t.Fatal(err)
	}
	run(t, o, "stats", "Translation to last initial submission: unavailable", false)
}

// TestSessionWindow labels legacy deltas and requires a baseline within the same log.
func TestSessionWindow(t *testing.T) {
	o := fixture(t)
	put(t, "usage.jsonl", `{"timestamp":"2026-01-01T00:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"cached_input_tokens":50,"output_tokens":10}}}}
{"timestamp":"2026-01-01T00:00:02Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":150,"cached_input_tokens":90,"output_tokens":20}}}}
{"timestamp":"2026-01-01T00:00:04Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":500,"cached_input_tokens":400,"output_tokens":200}}}}`)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"coordinator=usage.jsonl"}
	o.StartTime = "2026-01-01T00:00:01Z"
	run(t, o, "stats", "--start-time and --end-time", true)
	o.EndTime = "2026-01-01T00:00:03Z"
	run(t, o, "stats", "coordinator input=50 cached=40 uncached=10 output=10 total=60 source=legacy-cumulative", false)
	o.EndTime = "2026-01-01T00:00:05Z"
	run(t, o, "stats", "Selected span: 4s", false)
	run(t, o, "stats", "coordinator input=400 cached=350 uncached=50 output=190 total=590", false)
	o.StartTime = "2026-01-01T00:00:00Z"
	run(t, o, "stats", "coordinator tokens unavailable", false)
	o.StartTime = "2026-01-01T00:00:06Z"
	run(t, o, "stats", "after", true)
	o.StartTime = "yesterday"
	run(t, o, "stats", "--start-time", true)
}

// TestSessionRequests counts each local response in the inclusive window once.
func TestSessionRequests(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"translator=usage.jsonl"}
	o.StartTime, o.EndTime = "2026-01-01T00:00:01Z", "2026-01-01T00:00:03Z"
	const first = `{"timestamp":"2026-01-01T00:00:01Z","type":"token_usage_record","payload":{"thread_id":"local","response_id":"first","usage":{"input_tokens":100,"cached_input_tokens":80,"output_tokens":30,"reasoning_output_tokens":10}}}`
	const compact = `{"type":"compacted","payload":{"compaction_response_id":"summary"}}`
	rows := []string{
		`{"type":"session_meta","payload":{"id":"local","subagent_history_start_ordinal":2}}`,
		`{"type":"session_meta","payload":{"id":"parent"}}`,
		strings.Replace(first, "first", "inherited", 1),
		strings.NewReplacer("local", "parent", "first", "foreign").Replace(first),
		`{"timestamp":"2026-01-01T00:00:01Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":2000,"cached_input_tokens":500,"output_tokens":900}}}}`,
		first, first,
		`{"timestamp":"2026-01-01T00:00:03Z","type":"token_usage_record","payload":{"thread_id":"local","response_id":"summary","usage":{"input_tokens":50,"cached_input_tokens":10,"output_tokens":5}}}`,
		compact, compact,
		`{"timestamp":"2026-01-01T00:00:04Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":2500,"cached_input_tokens":600,"output_tokens":950}}}}`,
		strings.Replace(first, "01Z", "04Z", 1),
		strings.NewReplacer("01Z", "06Z", "first", "later").Replace(first),
	}
	put(t, "usage.jsonl", strings.Join(rows, "\n"))
	run(t, o, "stats", "translator input=150 cached=90 uncached=60 output=35 total=185 source=token_usage_record requests=2 compactions=1", false)
	// A repeated response and a cumulative increase cannot establish a new request.
	o.StartTime, o.EndTime = "2026-01-01T00:00:04Z", "2026-01-01T00:00:05Z"
	run(t, o, "stats", "translator tokens unavailable source=token_usage_record requests=0", false)
}

// TestSessionActivity counts executed searches in wrappers once and separates drafting from waiting.
func TestSessionActivity(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"translator=usage.jsonl"}
	o.StartTime, o.EndTime = "2026-01-01T00:00:00Z", "2026-01-01T00:02:00Z"
	const lookup = `{"timestamp":"2026-01-01T00:00:02Z","type":"event_msg","payload":{"thread_id":"local","type":"item_completed","item":{"type":"CommandExecution","id":"cmd","command":["bash","-lc","awk 'pattern' earlier.md"]}}}`
	const request = `{"timestamp":"2026-01-01T00:00:37.010Z","type":"token_usage_record","payload":{"thread_id":"local","response_id":"reply","usage":{"input_tokens":100,"cached_input_tokens":30,"output_tokens":1350}}}`
	rows := []string{
		`{"type":"session_meta","payload":{"id":"local","subagent_history_start_ordinal":1}}`,
		`{"type":"response_item","timestamp":"2026-01-01T00:00:00Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"parent"}}`,
		`{"type":"response_item","timestamp":"2026-01-01T00:00:01Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"a","input":"helper()"}}`,
		lookup, lookup, strings.Replace(lookup, "awk 'pattern'", "rg secret", 1),
		`{"type":"response_item","timestamp":"2026-01-01T00:00:03Z","payload":{"type":"custom_tool_call_output","call_id":"a"}}`,
		`{"timestamp":"2026-01-01T00:00:13Z","type":"event_msg","payload":{"thread_id":"local","type":"item_completed","item":{"type":"ContextCompaction","id":"one"},"started_at_ms":1767225606000,"completed_at_ms":1767225613000}}`,
		`{"type":"response_item","timestamp":"2026-01-01T00:00:37Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"b","input":"write('rg secret')"}}`,
		request, request,
		strings.NewReplacer("02Z", "38Z", "local", "other").Replace(lookup),
		strings.NewReplacer("02Z", "38Z", "awk 'pattern' earlier.md", "book advance <<'MD'\\nrg secret --wait 3m\\nMD").Replace(lookup),
		`{"type":"response_item","timestamp":"2026-01-01T00:00:39Z","payload":{"type":"custom_tool_call_output","call_id":"b"}}`,
		`{"type":"response_item","timestamp":"2026-01-01T00:00:40Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"c"}}`,
		strings.NewReplacer("02Z", "41Z", "awk 'pattern'", "book concordance --term").Replace(lookup),
		strings.NewReplacer("02Z", "41Z", "awk 'pattern' earlier.md", "book next --wait=3m").Replace(lookup),
		`{"type":"response_item","timestamp":"2026-01-01T00:00:42Z","payload":{"type":"custom_tool_call_output","call_id":"c"}}`,
	}
	put(t, "usage.jsonl", strings.Join(rows, "\n"))
	out := turn(t, o, "stats")
	for _, want := range []string{"executions=3 lookup_calls=2 lookup_elapsed=4s command_coverage=3/3", "wait_calls=1 wait_call_elapsed=2s other_calls=2 other_call_elapsed=4s", "long_responses=1 long_output=1350 long_elapsed=27s long_tokens_per_second=50.00"} {
		if !strings.Contains(out, want) || strings.Contains(out, "secret") {
			t.Fatalf("want %q, got %s", want, out)
		}
	}
	o.EndTime = "2026-01-01T00:00:41Z"
	run(t, o, "stats", "executions=2 lookup_calls=1 lookup_elapsed=2s", false)

	// A search after the translated prose is still part of the call.
	data := strings.Replace(strings.Join(rows, "\n"), `\nMD"`, `\nMD\nrg name earlier.md"`, 1)
	put(t, "usage.jsonl", data)
	run(t, o, "stats", "executions=2 lookup_calls=2 lookup_elapsed=4s", false)
	// A command seen before its enclosing call returns cannot supply
	// evidence for an unrelated completed execution.
	rows = append(rows[:3], rows[6:]...)
	o.EndTime = "2026-01-01T00:00:38Z"
	put(t, "usage.jsonl", strings.Join(rows, "\n"))
	run(t, o, "stats", "executions=1 lookup_calls=unavailable command_coverage=0/1", false)
	run(t, o, "stats", "wait_calls=unavailable", false)
}

// TestSessionEvidence rejects ambiguous costs instead of falling back to valid cumulative totals.
func TestSessionEvidence(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"reviewer=usage.jsonl"}
	o.StartTime, o.EndTime = "2026-01-01T00:00:01Z", "2026-01-01T00:00:03Z"
	const meta = `{"type":"session_meta","payload":{"id":"local"}}
`
	const totals = `{"timestamp":"2026-01-01T00:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":0,"cached_input_tokens":0,"output_tokens":0}}}}
{"timestamp":"2026-01-01T00:00:02Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":500,"cached_input_tokens":400,"output_tokens":200}}}}
`
	const row = `{"timestamp":"2026-01-01T00:00:02Z","type":"token_usage_record","payload":{"thread_id":"local","response_id":"reply","usage":{"input_tokens":10,"cached_input_tokens":0,"output_tokens":2}}}`
	const measured = "reviewer input=10 cached=0 uncached=10 output=2 total=12 source=token_usage_record requests=1"
	put(t, "usage.jsonl", meta+row)
	run(t, o, "stats", measured, false)
	for name, data := range map[string]string{
		"missing metadata": totals + row,
		"no thread":        meta + totals + strings.Replace(row, "local", "", 1),
		"no response":      meta + totals + strings.Replace(row, "reply", "", 1),
		"no timestamp":     meta + totals + strings.Replace(row, "timestamp", "missing", 1),
		"missing count":    meta + totals + strings.Replace(row, "input_tokens", "missing", 1),
		"negative":         meta + totals + strings.Replace(row, `"output_tokens":2`, `"output_tokens":-1`, 1),
		"invalid cache":    meta + totals + strings.Replace(row, `"cached_input_tokens":0`, `"cached_input_tokens":20`, 1),
		"overflow":         meta + totals + strings.Replace(row, ":10", ":9223372036854775807", 1),
		"conflict":         meta + totals + row + "\n" + strings.Replace(row, ":10", ":11", 1),
	} {
		t.Run(name, func(t *testing.T) {
			put(t, "usage.jsonl", data)
			run(t, o, "stats", "request", true)
		})
	}
	put(t, "usage.jsonl", meta+totals+row)
	run(t, o, "stats", measured, false)
	if err := os.Link("usage.jsonl", "alias.jsonl"); err != nil {
		t.Fatal(err)
	}
	o.Sessions = append(o.Sessions, "other=alias.jsonl")
	run(t, o, "stats", "duplicate session", true)
	o.Sessions[1] = "other=other.jsonl"
	put(t, "other.jsonl", meta+totals)
	run(t, o, "stats", "duplicate session", true)
	put(t, "other.jsonl", strings.ReplaceAll(meta+row, "local", "other"))
	run(t, o, "stats", "conflicting request", true)
	baseline, _, _ := strings.Cut(totals, "\n")
	reset := strings.Replace(baseline, "00Z", "03Z", 1) + "\n"
	o.Sessions = o.Sessions[:1]
	put(t, "usage.jsonl", meta+totals+strings.Replace(row, "local", "foreign", 1))
	run(t, o, "stats", "total=700 source=legacy-cumulative", false)
	put(t, "usage.jsonl", meta+totals+reset)
	run(t, o, "stats", "session counters reset", true)
	put(t, "usage.jsonl", meta+totals+reset+strings.Replace(row, "02Z", "03Z", 1))
	run(t, o, "stats", measured, false)
}

// TestNextInOrder covers continuity before validation, approval and duplicate work.
func TestNextInOrder(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
	}
	o.Entry = "0037"
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	run(t, o, "submit", "Submitted", false)
	o.Entry, o.Role = "", "translator"
	run(t, o, "next", "Ending 0037: Story", false)
	o.Role = "uploader"
	run(t, o, "next", "Validated 0037", false)
	run(t, o, "next", "No work", false)
	o.Role = "reviewer"
	var buf bytes.Buffer
	if err := Run(t.Context(), &buf, "next", o); err != nil {
		t.Fatal(err)
	}
	_, suffix, _ := strings.Cut(buf.String(), "Through 2: ")
	o.Entry, o.Checkpoint = "0037", "Through 2: "+strings.TrimSpace(suffix)
	buf.Reset()
	if err := Run(t.Context(), &buf, "next", o); err != nil {
		t.Fatal(err)
	}
	_, fp, _ := strings.Cut(buf.String(), "Fingerprint: ")
	o.Approve, o.Checkpoint = strings.TrimSpace(fp), ""
	run(t, o, "review", "Approved", false)
	o.Entry, o.Approve = "", ""
	run(t, o, "next", "No work", false)
}

// TestReviewerReadAhead checks that later reads preserve earlier edits and approval order.
func TestReviewerReadAhead(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
		put(t, "out/test/"+id+"/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	}
	o.Accept = true
	run(t, o, "validate", "0038", false)
	o.Entry, o.Role, o.Accept = "", "reviewer", false
	o.Entry, o.Checkpoint = "0037", lastThrough(t, turn(t, o, "next"))
	o.Findings = []string{"1=Use sprinted"}
	run(t, o, "next", "Entry: 0038", false)
	o.Checkpoint, o.Findings = "", nil
	run(t, o, "next", "No work", false)

	o.Accept = true
	run(t, o, "validate", "0037", false)
	o.Entry, o.Accept = "", false
	later := turn(t, o, "next")
	if !strings.Contains(later, "Entry: 0038") {
		t.Fatal(later)
	}
	const first = "out/test/0037/en.md"
	put(t, first, "# New title\n\nLittle Yuan sprinted.\n\nHe had 3 books.")
	run(t, o, "next", "stale reader checkpoint", true)
	put(t, first, "# Story\n\nLittle Yuan sprinted.\n\nHe had 3 books.")
	o.Entry, o.Checkpoint = "0038", lastThrough(t, later)
	revised := turn(t, o, "next")
	if !strings.Contains(revised, "Entry: 0037") || !strings.Contains(revised, "Changed [1]") {
		t.Fatal(revised)
	}
	o.Entry, o.Checkpoint = "0037", lastThrough(t, revised)
	run(t, o, "next", "No work", false)

	o.Checkpoint, o.Accept = "", true
	run(t, o, "validate", "0037", false)
	o.Entry, o.Accept = "", false
	_, key, _ := strings.Cut(turn(t, o, "next"), "Fingerprint: ")
	o.Entry, o.Approve = "0037", strings.TrimSpace(key)
	run(t, o, "review", "Approved 0037", false)
	o.Entry, o.Approve = "", ""
	run(t, o, "next", "Fingerprint: ", false)
}

// TestPendingReadAhead keeps new validation findings from blocking another reading.
func TestPendingReadAhead(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
		put(t, "out/test/"+id+"/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	}
	o.Entry, o.Accept = "0037", true
	run(t, o, "validate", "0037", false)
	o.Role, o.Accept = "reviewer", false
	through := lastThrough(t, turn(t, o, "next"))
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | nickname |\n")
	run(t, o, "validate", "Yuanzi", false)
	run(t, o, "review", "pending findings", true)
	o.Checkpoint = through
	run(t, o, "next", "Entry: 0038", false)
	o.Checkpoint, o.Accept = "", true
	run(t, o, "validate", "0037", false)
	o.Entry, o.Accept = "", false
	run(t, o, "next", "Fingerprint: ", false)
}

// TestReviewerGap stops at missing sources but can read past an unstarted draft.
func TestReviewerGap(t *testing.T) {
	o := fixture(t)
	o.Entry = "0038"
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0038/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Accept = true
	run(t, o, "validate", "0038", false)
	o.Entry, o.Role, o.Accept = "", "reviewer", false
	run(t, o, "next", "No work", false)
	run(t, o, "prepare", "0037", false)
	o.Entry, o.Checkpoint = "0038", lastThrough(t, turn(t, o, "next"))
	run(t, o, "next", "No work", false)
}

// TestRevisionCheckpoint keeps the next range of an explicitly selected published revision.
func TestRevisionCheckpoint(t *testing.T) {
	o := fixture(t)
	const draft = "# Story\n\nLittle Yuan ran.\n\nHe had 3 books."
	put(t, "bazel-bin/books/story/0037/en.md", draft)
	put(t, "books/story/files.json", `{"integrity":{"0037/en.md":"`+digest([]byte(draft))+`"}}`)
	replaceSource(t, "0037", "# 第37章\n\n小遠跑了。\n\n他有3本書。")
	o.Entry, o.Role, o.Limit = "0037", "reviewer", 1
	run(t, o, "prepare", "0037", false)
	o.Checkpoint = lastThrough(t, turn(t, o, "next"))
	run(t, o, "next", "Through 2:", false)
}

// TestMissingCheckpointDraft refuses to switch tasks when a checkpoint cannot be saved.
func TestMissingCheckpointDraft(t *testing.T) {
	o := fixture(t)
	o.Entry = "0038"
	run(t, o, "prepare", "0038", false)
	put(t, "out/test/0038/en.md", "# Story\n\nLittle Yuan ran.")
	o.Role, o.Wait = "reviewer", time.Second
	o.Checkpoint = lastThrough(t, turn(t, o, "next"))
	if err := os.Remove("out/test/0038/en.md"); err != nil {
		t.Fatal(err)
	}
	run(t, o, "next", "checkpoint 0038", true)
}

// TestChunkFeedback keeps a request alive across appends while the reviewer continues reading.
func TestChunkFeedback(t *testing.T) {
	o := fixture(t)
	o.Entry = "0037"
	run(t, o, "prepare", "0037", false)
	const file = "out/test/0037/en.md"
	put(t, file, "# Run\n\nLittle Yuan ran.")
	o.Partial = true
	run(t, o, "submit", "Shared", false)
	o.Partial = false
	o.Role = "reviewer"
	var out bytes.Buffer
	if err := Run(t.Context(), &out, "next", o); err != nil {
		t.Fatal(err)
	}
	_, key, _ := strings.Cut(out.String(), "Through 1: ")
	o.Checkpoint = "Through 1: " + strings.TrimSpace(key)
	put(t, file, "# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	o.Findings = []string{"2=unread"}
	run(t, o, "next", "block", true)
	o.Findings = []string{"1=Use sprinted"}
	run(t, o, "next", "[2]", false)
	o.Checkpoint, o.Findings = "", nil
	o.Partial = true
	run(t, o, "submit", "Use sprinted", false)
	o.Partial = false
	o.Role = "uploader"
	run(t, o, "next", "No work", false)
	run(t, o, "submit", "Use sprinted", false)
	o.Role = "translator"
	run(t, o, "next", "Use sprinted", false)
	o.Role = "uploader"
	run(t, o, "next", "Validated", false)
	o.Role = "translator"
	run(t, o, "next", "Use sprinted", false)
	put(t, file, "# Run\n\nLittle Yuan sprinted.\n\nHe had 3 books.")
	run(t, o, "submit", "Submitted", false)
	o.Role = "reviewer"
	run(t, o, "next", "Changed [1]", false)
	o.Role = "uploader"
	run(t, o, "next", "Validated", false)
	o.Role = "translator"
	run(t, o, "next", "No work", false)
}

// lastThrough extracts the final range shown after any saved checkpoint.
func lastThrough(t *testing.T, output string) string {
	t.Helper()
	output = strings.TrimSpace(output)
	line := output[strings.LastIndexByte(output, '\n')+1:]
	if !strings.HasPrefix(line, "Through ") {
		t.Fatalf("no final range in %s", output)
	}
	return line
}

// TestConcurrentCheckpoint requires a fresh read of edits made during a full-range review.
func TestConcurrentCheckpoint(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Start = "0037", "reviewer", 1
	replaceSource(t, o.Entry, "# T\n\n甲\n\n乙\n\n丙\n\n丁")
	run(t, o, "prepare", "0037", false)
	const file = "out/test/0037/en.md"
	const draft = "# Story\n\nOne\n\nTwo\n\nThree\n\nFour"
	put(t, file, draft)
	o.Checkpoint = lastThrough(t, turn(t, o, "next"))
	put(t, file, strings.Replace(draft, "Two", "Second", 1))
	o.Accept = true
	run(t, o, "validate", "0037", false)
	run(t, o, "compare", "mismatch", true)
	o.Findings = []string{"2=stale correction"}
	out := turn(t, o, "next")
	for _, want := range []string{"Skipped", "[1]", "Changed [2]", "Before: Two", "After: Second", "[3]", "Through 4:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "[4]") {
		t.Fatal(out)
	}
	o.Findings = nil
	run(t, o, "next", "checkpoint", true)
	o.Checkpoint = lastThrough(t, out)
	approval := o
	approval.Checkpoint = ""
	_, fp, _ := strings.Cut(turn(t, approval, "review"), "Fingerprint: ")
	approval.Approve = strings.TrimSpace(fp)
	run(t, approval, "review", "checkpoint", true)
	run(t, o, "next", "Fingerprint:", false)
	run(t, approval, "review", "Approved", false)
}

// TestConcurrentFindings preserves earlier requests and only records unchanged inspected wording.
func TestConcurrentFindings(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Limit = "0037", "reviewer", 1
	replaceSource(t, o.Entry, "# T\n\n甲\n\n乙\n\n丙\n\n丁")
	run(t, o, "prepare", "0037", false)
	const file = "out/test/0037/en.md"
	const draft = "# Story\n\nOne\n\nTwo\n\nThree"
	put(t, file, draft)
	o.Checkpoint = lastThrough(t, turn(t, o, "next"))
	o.Findings, o.Limit = []string{"1=first request"}, 2
	o.Checkpoint = lastThrough(t, turn(t, o, "next"))
	o.Findings = []string{"2=stale request", "3=third request"}
	put(t, file, strings.Replace(draft, "Story", "New title", 1))
	run(t, o, "next", "checkpoint", true)
	put(t, file, strings.Replace(draft, "Two", "Second", 1)+"\n\nFour")
	run(t, o, "next", "[4]", false)
	o.Checkpoint, o.Findings, o.Partial = "", nil, true
	out := turn(t, o, "submit")
	if !strings.Contains(out, "first request") || !strings.Contains(out, "third request") || strings.Contains(out, "stale request") {
		t.Fatal(out)
	}
}

// TestConcurrentSource rejects unshown ranges, removals and a restaged reference.
func TestConcurrentSource(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Start, o.Limit = "0037", "reviewer", 1, 1
	run(t, o, "prepare", "0037", false)
	const file = "out/test/0037/en.md"
	const draft = "# Story\n\nOne\n\nTwo"
	put(t, file, draft)
	manual := lastThrough(t, turn(t, o, "compare"))
	o.Limit = 2
	displayed := lastThrough(t, turn(t, o, "next"))
	o.Checkpoint = manual
	run(t, o, "next", "checkpoint", true)
	o.Checkpoint = displayed
	put(t, file, "# Story\n\nOne")
	run(t, o, "next", "shorter", true)
	put(t, file, draft)
	o.Input = "repair.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠跑了！\n\n他有3本書。")
	run(t, o, "prepare", "0037", false)
	run(t, o, "next", "checkpoint", true)
	o.Checkpoint = ""
	run(t, o, "next", "[1]", false)
}

// TestRestagedFeedback skips an empty correction receipt left by an undrafted original.
func TestRestagedFeedback(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit, o.Stage = "0037", 2, true
	run(t, o, "prepare", "2 new", false)
	o.Stage, o.Input = false, "replacement.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠走了。\n\n他有3本書。")
	run(t, o, "prepare", o.Entry, false)
	o.Entry, o.Input = "0038", ""
	put(t, "out/test/0038/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	run(t, o, "submit", "Submitted", false)
}
