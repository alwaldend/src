package translation

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// turn collects the next local translation handoff.
func turn(t *testing.T, o Options, op string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Run(t.Context(), &b, op, o); err != nil {
		t.Fatalf("%s: %v\n%s", op, err, b.String())
	}
	return b.String()
}

// cursor extracts the exact position printed alongside the next source range.
func cursor(t *testing.T, output string) string {
	t.Helper()
	_, tail, ok := strings.Cut(output, "Advance: ")
	if !ok {
		t.Fatalf("no position in %q", output)
	}
	token, _, _ := strings.Cut(tail, "\n")
	return token
}

// replacement uses the exact Fix token shown for an open finding.
func replacement(t *testing.T, output, target, text string) string {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, "Fix: "+target+":") {
			return strings.TrimPrefix(line, "Fix: ") + "=" + text
		}
	}
	t.Fatalf("no correction token for %s in %s", target, output)
	return ""
}

// TestTranslatorWindow checks bounded input and avoids replaying distant terms.
func TestTranslatorWindow(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "| 小遠 | Little Yuan | name |\n| 書 | book | noun |\n")
	run(t, o, "prepare", "0037", false)
	o.Role, o.Limit = "translator", 1
	out := turn(t, o, "next")
	if !strings.Contains(out, "[1] 小遠跑了。") || !strings.Contains(out, "Little Yuan") ||
		strings.Contains(out, "他有3本書。") || strings.Contains(out, "noun") {
		t.Fatalf("unbounded source or glossary: %s", out)
	}
	cursor(t, out)
}

// TestTranslatorContinuity checks the book, arc and frozen entry context on start and recovery.
func TestTranslatorContinuity(t *testing.T) {
	o := fixture(t)
	put(t, "books/story/glossary.md", "---\ntitle: Style guide\n---\n\n## English\n\nUse dry humor\nand past tense.\n\n## People\n\n| 小遠 | Little Yuan | name |\n| 小林 | Lin | name |\n")
	put(t, "out/test/arc.md", "The brothers are estranged.")
	put(t, "out/test/notes.md", "- [ ] Who has the key?")
	o.Role, o.Limit = "translator", 1
	run(t, o, "prepare", "0037", false)
	frozen, err := os.ReadFile("out/test/0037/frozen")
	if err != nil {
		t.Fatal(err)
	}
	put(t, "out/test/0037/brief.md", string(frozen)+"\n\n書 means books here.")
	context := []string{"Use dry humor\nand past tense.", "brothers are estranged", "Who has the key?", "書 means books here."}
	first := turn(t, o, "next")
	o.At, o.Chunk = cursor(t, first), strings.NewReader("# Run\n\nLittle Yuan ran.")
	second := turn(t, o, "advance")
	o.At, o.Chunk = "", nil
	resume := turn(t, o, "next")
	for _, want := range context {
		if !strings.Contains(first, want) || strings.Contains(second, want) || !strings.Contains(resume, want) {
			t.Errorf("unexpected context %q on start, continuation or recovery:\n%s\n%s\n%s", want, first, second, resume)
		}
	}
	if strings.Contains(first, "Style guide") || strings.Contains(first, "Lin") || !strings.Contains(first, "Little Yuan") ||
		!strings.Contains(resume, "Draft ending: Run") || cursor(t, second) != cursor(t, resume) {
		t.Fatalf("unexpected glossary or position:\n%s\n%s", first, resume)
	}
	o.Entry, o.Input = "0037", "repaired.md"
	put(t, o.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n小遠跑了。\n\n他有3封信。")
	run(t, o, "prepare", "0037", false)
	if got := turn(t, o, "next"); strings.Contains(got, "書 means books here.") || !strings.Contains(got, "他有3封信。") {
		t.Fatalf("stale brief or source: %s", got)
	}
}

// TestTranslatorContextLimit verifies that one long paragraph cannot flood the next handoff.
func TestTranslatorContextLimit(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	o.Role = "translator"
	first := strings.Repeat("船", 1024)
	put(t, "out/test/arc.md", first+"distant history")
	got := turn(t, o, "next")
	if !strings.Contains(got, first) || strings.Contains(got, "distant history") || !strings.Contains(got, "小遠跑了。") {
		t.Fatalf("unbounded or incomplete context: %s", got)
	}
}

// TestAdvance exercises a retry, an early correction and both automatic handoffs.
func TestAdvance(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
	}
	o.Entry, o.Role, o.Limit = "", "translator", 1
	first := cursor(t, turn(t, o, "next"))
	o.At, o.Chunk = first, strings.NewReader("# Run\n\nLittle Yuan ran.")
	out := turn(t, o, "advance")
	if !strings.Contains(out, "Shared 0037") || !strings.Contains(out, "[2] 他有3本書。") {
		t.Fatal(out)
	}
	o.Chunk = strings.NewReader("Duplicate")
	run(t, o, "advance", "stale", true)
	reader := o
	reader.At, reader.Chunk, reader.Role = "", nil, "uploader"
	run(t, reader, "next", "No work", false)
	reader.Role, reader.Entry = "reviewer", "0037"
	reader.Checkpoint = lastThrough(t, turn(t, reader, "next"))
	reader.Findings = []string{"1=Use sprinted"}
	run(t, reader, "next", "Requested", false)
	resume := o
	resume.At, resume.Chunk = "", nil
	if recovery := turn(t, resume, "next"); !strings.Contains(recovery, "1=Use sprinted") || cursor(t, recovery) != cursor(t, out) {
		t.Fatal(recovery)
	}
	o.At, o.Chunk = cursor(t, out), strings.NewReader("He had 3 books.")
	out = turn(t, o, "advance")
	for _, want := range []string{"Submitted 0037", "1=Use sprinted", "小遠跑了。", "Little Yuan ran.", "Ending 0037", "Entry: 0038"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
	uploader := Options{Book: o.Book, From: o.From, To: o.To, Work: o.Work, Limit: 1, Role: "uploader"}
	run(t, uploader, "next", "Validated 0037", false)
	o.At, o.Chunk = cursor(t, out), strings.NewReader("# Another\n\nLittle Yuan ran.")
	o.Fixes = []string{replacement(t, out, "0037:1", "Little Yuan sprinted.")}
	out = turn(t, o, "advance")
	if !strings.Contains(out, "Submitted 0037") || !strings.Contains(out, "Shared 0038") || strings.Contains(out, "Use sprinted") {
		t.Fatal(out)
	}
	run(t, uploader, "next", "Validated 0037", false)
	reader.Checkpoint, reader.Findings = "", nil
	run(t, reader, "next", "Changed [1]", false)
	o.At, o.Chunk = "", nil
	o.Role = "translator"
	run(t, o, "advance", "correction", true)
	b, err := os.ReadFile("out/test/0037/en.md")
	if err != nil || !strings.Contains(string(b), "Little Yuan sprinted.\n\nHe had 3 books.") {
		t.Fatalf("%v %s", err, b)
	}
}

// TestAdvanceAuthor uses the closest trusted credit for the same source author.
func TestAdvanceAuthor(t *testing.T) {
	const source = "---\ntitle: 故事\nauthor: 林青\n---\n\n小遠跑了。"
	const explicit = "---\ntitle: Run\nauthor: Qing Lin\n---\n\nLittle Yuan ran."
	for _, tc := range []struct {
		// name describes the available credit or override.
		name string
		// original is the new entry's source.
		original string
		// opening is the translator's first chunk.
		opening string
		// want is the expected localized credit, if any.
		want string
	}{
		{"heading", source, "# Run\n\nLittle Yuan ran.", "Lin Qing"},
		{"yaml", source, "---\ntitle: Run\n---\n\nLittle Yuan ran.", "Lin Qing"},
		{"explicit", source, explicit, "Qing Lin"},
		{"different author", strings.Replace(source, "林青", "林清", 1), "# Run\n\nLittle Yuan ran.", ""},
		{"no author", "# 故事\n\n小遠跑了。", "# Run\n\nLittle Yuan ran.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := fixture(t)
			replaceSource(t, "0037", source)
			replaceSource(t, "0038", tc.original)
			o.Entry = "0037"
			turn(t, o, "prepare")
			put(t, o.Work+"/0037/en.md", "---\ntitle: Story\nauthor: Lin Qing\n---\n\nLittle Yuan ran.")
			o.Accept = true
			turn(t, o, "validate")
			approve(t, o, "0037")

			o.Entry, o.Accept = "0038", false
			turn(t, o, "prepare")
			o.Role = "translator"
			o.At, o.Chunk = cursor(t, turn(t, o, "next")), strings.NewReader(tc.opening)
			turn(t, o, "advance")
			draft, err := parse([]byte(groupFile(t, o.Work+"/0038/en.md")))
			if err != nil || draft.Author != tc.want || draft.Title != "Run" {
				t.Fatalf("draft %+v, want Run by %q: %v", draft, tc.want, err)
			}
		})
	}
}

// TestAdvanceAuthorDuringReview skips a more recent, unapproved translation.
func TestAdvanceAuthorDuringReview(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038", "0065"} {
		replaceSource(t, id, "---\ntitle: 故事\nauthor: 林青\n---\n\n小遠跑了。")
		o.Entry = id
		turn(t, o, "prepare")
	}
	o.Accept = true
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		credit := "Lin Qing"
		if id == "0038" {
			credit = "Unreviewed"
		}
		put(t, o.Work+"/"+id+"/en.md", "---\ntitle: Story\nauthor: "+credit+"\n---\n\nLittle Yuan ran.")
		turn(t, o, "validate")
	}
	approve(t, o, "0037")
	o.Entry, o.Accept, o.Role = "0065", false, "translator"
	o.At, o.Chunk = cursor(t, turn(t, o, "next")), strings.NewReader("# Run\n\nLittle Yuan ran.")
	turn(t, o, "advance")
	if got := groupFile(t, o.Work+"/0065/en.md"); !strings.Contains(got, `author: "Lin Qing"`) {
		t.Fatalf("lost approved credit: %s", got)
	}
}

// TestAdvanceGuard rejects input that could overwrite progress or change block alignment.
func TestAdvanceGuard(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role = "0037", "translator"
	run(t, o, "prepare", "0037", false)
	o.At = cursor(t, turn(t, o, "next"))
	o.Entry = ""
	const first = "# Run\n\nLittle Yuan ran."
	for input, want := range map[string]string{
		"":                           "nonempty",
		"No title":                   "title",
		first + "\n\nTwo.\n\nThree.": "exceeds",
	} {
		o.Chunk = strings.NewReader(input)
		run(t, o, "advance", want, true)
	}
	o.Fixes = []string{"0037:1=Unrequested."}
	o.Chunk = strings.NewReader(first)
	run(t, o, "advance", "correction", true)
	o.Fixes = nil
	repair := o
	repair.Entry, repair.Input = "0037", "repaired.md"
	put(t, repair.Input, "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n他跑了。\n\n他有3本書。")
	run(t, repair, "prepare", "0037", false)
	o.Chunk = strings.NewReader(first)
	run(t, o, "advance", "stale", true)
	if _, err := os.Stat("out/test/0037/en.md"); !os.IsNotExist(err) {
		t.Fatalf("invalid update created a draft: %v", err)
	}
}

// TestAdvanceCorrections checks edits without an append and changes to a partial chapter.
func TestAdvanceCorrections(t *testing.T) {
	o := fixture(t)
	o.Role = "translator"
	run(t, o, "prepare", "0037", false)
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = strings.NewReader("---\ntitle: Run\nauthor: Test Author\n---\n\nLittle Yuan ran.")
	next := cursor(t, turn(t, o, "advance"))
	reviewer := Options{Book: o.Book, From: o.From, To: o.To, Work: o.Work, Limit: 1, Role: "reviewer", Entry: "0037"}
	reviewer.Checkpoint = lastThrough(t, turn(t, reviewer, "next"))
	reviewer.Findings = []string{"0=Retitle", "1=Use sprinted"}
	run(t, reviewer, "next", "Requested", false)
	o.At, o.Chunk = "", nil
	o.Role = "translator"
	o.Fixes = []string{"0037:0=Sprint", "0037:1=Split\n\nblock"}
	run(t, o, "advance", "replacement", true)
	o.Fixes = []string{replacement(t, turn(t, o, "next"), "0037:0", "Sprint")}
	out := turn(t, o, "advance")
	if !strings.Contains(out, "1=Use sprinted") || strings.Contains(out, "0=Retitle") ||
		!strings.Contains(out, "[2] 他有3本書。") || cursor(t, out) == next {
		t.Fatal(out)
	}
	o.At, o.Fixes = next, nil
	o.Chunk = strings.NewReader("He had 3 books.")
	run(t, o, "advance", "stale", true)
	o.At, o.Fixes = cursor(t, out), []string{replacement(t, out, "0037:1", "Little Yuan sprinted.")}
	o.Chunk = strings.NewReader("He had 3 books.")
	run(t, o, "advance", "Submitted", false)
	b, err := os.ReadFile("out/test/0037/en.md")
	if err != nil || !strings.Contains(string(b), "# Sprint\n\nLittle Yuan sprinted.\n\nHe had 3 books.") || !strings.Contains(string(b), "Test Author") {
		t.Fatalf("%v %s", err, b)
	}
	o.Entry = "0037"
	stats := turn(t, o, "stats")
	if strings.Count(stats, " drafting blocks=") != 2 || !strings.Contains(stats, "blocks=1-1 words=3 ") ||
		!strings.Contains(stats, "blocks=2-2 words=4 ") {
		t.Fatalf("corrections or metadata counted as new prose: %s", stats)
	}
}

// TestAdvanceUnchangedRange keeps feedback and timing while avoiding a repeated handoff.
func TestAdvanceUnchangedRange(t *testing.T) {
	o := fixture(t)
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		run(t, o, "prepare", id, false)
	}
	o.Entry, o.Role = "", "translator"
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = strings.NewReader("# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
	synctest.Test(t, func(t *testing.T) {
		original := cursor(t, turn(t, o, "advance"))
		reader := Options{Book: o.Book, From: o.From, To: o.To, Work: o.Work, Limit: 2, Role: "reviewer", Entry: "0037"}
		reader.Checkpoint = lastThrough(t, turn(t, reader, "next"))
		reader.Findings = []string{"1=Use sprinted", "2=Spell out three"}
		run(t, reader, "next", "Requested", false)
		o.At, o.Chunk = "", nil
		out := turn(t, o, "next")
		if cursor(t, out) != original {
			t.Fatal(out)
		}
		time.Sleep(10 * time.Second)
		o.Fixes = []string{replacement(t, out, "0037:1", "Little Yuan sprinted.")}
		got := turn(t, o, "advance")
		if !strings.Contains(got, "2=Spell out three") || strings.Contains(got, "1=Use sprinted") ||
			strings.Contains(got, "[1] 小遠跑了。") || strings.Contains(got, "Ending 0037") || cursor(t, got) != original {
			t.Fatalf("expected feedback without replay: %s", got)
		}
		time.Sleep(5 * time.Second)
		o.Fixes, o.At, o.Chunk = nil, original, strings.NewReader("# Run\n\nLittle Yuan ran.")
		partial := cursor(t, turn(t, o, "advance"))
		o.Entry = "0038"
		run(t, o, "stats", "blocks=1-1 words=3 elapsed=15s", false)
		o.Entry, o.At, o.Chunk = "", "", nil
		o.Fixes = []string{replacement(t, got, "0037:2", "He had three books.")}
		if out := turn(t, o, "advance"); strings.Contains(out, "[2] 他有3本書。") || cursor(t, out) != partial {
			t.Fatalf("replayed partial range: %s", out)
		}
		if out := turn(t, o, "next"); !strings.Contains(out, "[2] 他有3本書。") || cursor(t, out) != partial {
			t.Fatalf("lost active range on recovery: %s", out)
		}
	})
}

// TestDraftingTime measures from delivery of each range through receipt of its last byte.
func TestDraftingTime(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role = "0037", "translator"
	run(t, o, "prepare", "0037", false)
	synctest.Test(t, func(t *testing.T) {
		run(t, o, "next", "Advance:", false)
		time.Sleep(time.Hour)
		o.At = cursor(t, turn(t, o, "next"))
		time.Sleep(10 * time.Second)
		input, writer := io.Pipe()
		go func() {
			time.Sleep(20 * time.Second)
			_, err := io.WriteString(writer, "# Run\n\nLittle Yuan ran.")
			writer.CloseWithError(err)
		}()
		o.Chunk = input
		o.At = cursor(t, turn(t, o, "advance"))
		time.Sleep(15 * time.Second)
		o.Chunk = strings.NewReader("He had 3 books.")
		run(t, o, "advance", "Submitted", false)
		stats := turn(t, o, "stats")
		for _, want := range []string{
			"0037 drafting blocks=1-1 words=3 elapsed=30s wpm=6.0 start=2000-01-01T01:00:00Z end=2000-01-01T01:00:30Z",
			"0037 drafting blocks=2-2 words=4 elapsed=15s wpm=16.0 start=2000-01-01T01:00:30Z end=2000-01-01T01:00:45Z",
			"Observed span:",
		} {
			if !strings.Contains(stats, want) {
				t.Fatalf("missing %q in %s", want, stats)
			}
		}
	})
}

// TestDraftingRepair keeps measured work separate across repeated source repairs.
func TestDraftingRepair(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Limit = "0037", "translator", 1
	run(t, o, "prepare", "0037", false)
	repair := o
	repair.Input = "repair.md"
	const header = "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n"
	const first = "0037 superseded drafting revision=1 blocks=1-1 words=3 elapsed=30s wpm=6.0"
	const second = "blocks=2-2 words=4 elapsed=15s wpm=16.0"
	synctest.Test(t, func(t *testing.T) {
		o.At = cursor(t, turn(t, o, "next"))
		time.Sleep(30 * time.Second)
		o.Chunk = strings.NewReader("# Run\n\nLittle Yuan ran.")
		run(t, o, "advance", "Shared", false)

		put(t, repair.Input, header+"他跑了。\n\n他有3本書。")
		run(t, repair, "prepare", "0037", false)
		stats := turn(t, o, "stats")
		if !strings.Contains(stats, first) || !strings.Contains(stats, "0037 drafting unavailable") ||
			strings.Count(stats, "blocks=") != 1 {
			t.Fatalf("previous drafting lost or counted as current after repair: %s", stats)
		}
		o.At = cursor(t, turn(t, repair, "next"))
		time.Sleep(15 * time.Second)
		o.Chunk = strings.NewReader("He had 3 books.")
		run(t, o, "advance", "Submitted", false)
		run(t, repair, "prepare", "0037", false)
		stats = turn(t, o, "stats")
		if !strings.Contains(stats, first) || !strings.Contains(stats, "0037 drafting "+second) ||
			strings.Count(stats, "blocks=") != 2 {
			t.Fatalf("retry changed drafting history: %s", stats)
		}
		put(t, repair.Input, header+"小遠跑了。\n\n他有三本書。")
		run(t, repair, "prepare", "0037", false)
		stats = turn(t, o, "stats")
		if !strings.Contains(stats, first) || !strings.Contains(stats, "0037 superseded drafting revision=2 "+second) ||
			!strings.Contains(stats, "0037 drafting unavailable") || strings.Count(stats, "blocks=") != 2 {
			t.Fatalf("second repair conflated drafting revisions: %s", stats)
		}
	})
}

// TestDraftingRepairStale rejects a pre-repair receipt left behind by an interrupted
// restage, even if a later correction restores the same source bytes.
func TestDraftingRepairStale(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Role, o.Limit = "0037", "translator", 1
	repair := o
	repair.Input = "repair.md"
	const original = "---\ntitle: 第37章\nsource: https://example.org/0037\n---\n\n他跑了。\n\n他有3本書。"
	put(t, repair.Input, original)
	run(t, repair, "prepare", "0037", false)
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = strings.NewReader("# Run\n\nHe ran.")
	run(t, o, "advance", "Shared", false)
	const path = "out/test/0037/drafting"
	stale, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	put(t, repair.Input, original+"\n\n他回來了。")
	run(t, repair, "prepare", "0037", false)
	put(t, path, string(stale))
	put(t, repair.Input, original)
	run(t, repair, "prepare", "0037", false)
	stats := turn(t, o, "stats")
	if strings.Contains(stats, "blocks=") || !strings.Contains(stats, "0037 drafting unavailable") {
		t.Fatalf("reused a stale drafting receipt: %s", stats)
	}
	put(t, path, string(stale))
	put(t, "out/test/0037/frozen", "broken")
	put(t, "out/test/0037/drafting.start", "interrupted")
	run(t, repair, "prepare", "0037", false)
	if stats := turn(t, o, "stats"); strings.Contains(stats, "blocks=") {
		t.Fatalf("restoring a damaged freeze revived a stale drafting receipt: %s", stats)
	}
	if _, err := os.Stat("out/test/0037/drafting.start"); !os.IsNotExist(err) {
		t.Fatal("damaged freeze retained its old drafting clock")
	}
}

// TestDraftingRecovery permits a valid append without trusting stale timing data.
func TestDraftingRecovery(t *testing.T) {
	for _, issue := range []string{"missing", "stale", "malformed", "future"} {
		t.Run(issue, func(t *testing.T) {
			o := fixture(t)
			o.Entry, o.Role = "0037", "translator"
			run(t, o, "prepare", "0037", false)
			run(t, o, "stats", "0037 drafting unavailable", false)
			o.At = cursor(t, turn(t, o, "next"))
			const path = "out/test/0037/drafting.start"
			switch issue {
			case "missing":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "stale":
				put(t, path, "0037:1:stale\n2000-01-01T00:00:00Z")
			case "malformed":
				put(t, path, o.At+"\nbroken")
			case "future":
				put(t, path, o.At+"\n2999-01-01T00:00:00Z")
			}
			o.Chunk = strings.NewReader("# Run\n\nLittle Yuan ran.\n\nHe had 3 books.")
			run(t, o, "advance", "Submitted", false)
			run(t, o, "stats", "0037 drafting blocks=1-2 words=7 elapsed=unavailable wpm=unavailable", false)
		})
	}
}

// TestTranslatorNotes preserves open questions without replaying the entire book.
func TestTranslatorNotes(t *testing.T) {
	o := fixture(t)
	put(t, "out/test/notes.md", "- [ ] Who sent the letter?\nOld summary\nA\nB\nC\n\n")
	run(t, o, "prepare", "0037", false)
	o.Role = "translator"
	got := turn(t, o, "next")
	if !strings.Contains(got, "Who sent the letter?") || !strings.Contains(got, "A\nB\nC") || strings.Contains(got, "Old summary") {
		t.Fatalf("unexpected notes: %s", got)
	}
}

// TestAdvanceRepeatedFix keeps an old correction from overwriting a newer request.
func TestAdvanceRepeatedFix(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nOriginal")
	reviewer := o
	reviewer.Entry, reviewer.Role = "0037", "reviewer"
	request := func() {
		reviewer.Checkpoint = lastThrough(t, turn(t, reviewer, "next"))
		reviewer.Findings = []string{"1=Revise this"}
		run(t, reviewer, "next", "Requested", false)
		reviewer.Checkpoint, reviewer.Findings = "", nil
	}
	request()
	o.Role = "translator"
	o.Fixes = []string{replacement(t, turn(t, o, "next"), "0037:1", "Second")}
	run(t, o, "advance", "Shared", false)
	request()
	old := o
	o.Fixes = []string{replacement(t, turn(t, o, "next"), "0037:1", "Third")}
	run(t, o, "advance", "Shared", false)
	request()
	run(t, old, "advance", "correction", true)
	run(t, o, "next", "Third", false)
}

// pinChange simulates new pins arriving while the translator supplies the chunk.
type pinChange struct {
	// t owns the temporary fixture.
	t *testing.T
	// text is the remaining Markdown input.
	text *strings.Reader
}

// Read changes the on-disk manifest before supplying translated paragraphs.
func (r pinChange) Read(p []byte) (int, error) {
	replaceSource(r.t, "0037", "# Changed\n\nNew.")
	return r.text.Read(p)
}

// TestAdvancePins rejects pin drift before replacing any local draft.
func TestAdvancePins(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	o.Role = "translator"
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = pinChange{t, strings.NewReader("# First\n\nOne.")}
	run(t, o, "advance", "pins changed", true)
	if _, err := os.Stat("out/test/0037/en.md"); !os.IsNotExist(err) {
		t.Fatal("draft written after pins changed")
	}
}

// TestAdvanceHeading permits a repeated heading only at a corresponding source heading.
func TestAdvanceHeading(t *testing.T) {
	o := fixture(t)
	replaceSource(t, "0037", "# Title\n\nOne\n\n# Part II\n\nTwo")
	run(t, o, "prepare", "0037", false)
	o.Role = "translator"
	o.At = cursor(t, turn(t, o, "next"))
	o.Chunk = strings.NewReader("# Title\n\nOne\n\nTwo\n\n# Extra")
	run(t, o, "advance", "heading", true)
	o.Chunk = strings.NewReader("# Title\n\nOne\n\n# Section II\n\nTwo")
	run(t, o, "advance", "Submitted", false)
}

// TestSessionCompactionTime counts distinct local completions independently of response costs.
func TestSessionCompactionTime(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"translator=usage.jsonl"}
	o.StartTime, o.EndTime = "1970-01-01T00:00:01Z", "1970-01-01T00:00:04Z"
	const event = `{"timestamp":"1970-01-01T00:00:02.020Z","type":"event_msg","payload":{"type":"item_completed","thread_id":"local","item":{"type":"ContextCompaction","id":"one"},"started_at_ms":1000,"completed_at_ms":2000}}`
	rows := []string{
		`{"type":"session_meta","payload":{"id":"local","subagent_history_start_ordinal":1}}`,
		strings.Replace(event, "one", "inherited", 1),
		strings.NewReplacer("local", "parent", "one", "other").Replace(event),
		strings.NewReplacer("item_completed", "item_started", "one", "started").Replace(event),
		`{"timestamp":"1970-01-01T00:00:02Z","type":"token_usage_record","payload":{"thread_id":"local","response_id":"summary","usage":{"input_tokens":10,"cached_input_tokens":4,"output_tokens":2}}}`,
		`{"type":"compacted","payload":{"compaction_response_id":"summary"}}`,
		event, event,
		strings.NewReplacer("one", "two", "1000", "3500", "2000", "4000", "02.020Z", "04.020Z").Replace(event),
		strings.NewReplacer("one", "later", "2000", "4100", "02.020Z", "04.120Z").Replace(event),
		strings.NewReplacer("one", "missing", `"started_at_ms":1000,`, "").Replace(event),
	}
	put(t, "usage.jsonl", strings.Join(rows, "\n"))
	run(t, o, "stats", "total=12 source=token_usage_record requests=1 compactions=1 compaction_elapsed=1.5s timed_compactions=2/3", false)

	// Elapsed time can be measured without token counters. Missing evidence is distinct from zero.
	const meta = `{"type":"session_meta","payload":{"id":"local"}}` + "\n"
	put(t, "usage.jsonl", meta+strings.Replace(event, "1000", "2000", 1))
	run(t, o, "stats", "translator tokens unavailable compaction_elapsed=0s timed_compactions=1/1", false)
	for _, incomplete := range []string{
		strings.Replace(event, "1000", "3000", 1), // Ends before starting.
		strings.Replace(event, "1000", "999", 1),  // Starts outside the selected window.
		strings.Replace(event, "2000", "null", 1), // Log time cannot supply a missing finish.
	} {
		put(t, "usage.jsonl", meta+incomplete)
		run(t, o, "stats", "compaction_elapsed=unavailable timed_compactions=0/1", false)
	}
	put(t, "usage.jsonl", meta)
	run(t, o, "stats", "compaction_elapsed=unavailable timed_compactions=0/0", false)
}
