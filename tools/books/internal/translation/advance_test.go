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
	if !strings.Contains(out, "1=Use sprinted") || strings.Contains(out, "0=Retitle") {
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
			"0037 drafting blocks=1-1 words=3 elapsed=30s wpm=6.0",
			"0037 drafting blocks=2-2 words=4 elapsed=15s wpm=16.0",
			"Observed span:",
		} {
			if !strings.Contains(stats, want) {
				t.Fatalf("missing %q in %s", want, stats)
			}
		}
	})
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
