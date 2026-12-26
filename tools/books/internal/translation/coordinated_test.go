package translation

import (
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// reviewQueue stages submitted entries with an ambiguous name in the first.
func reviewQueue(t *testing.T, ids ...string) Options {
	t.Helper()
	o := fixture(t)
	replaceSource(t, "0037", "---\ntitle: 後記\nauthor: 小王\nkind: author-note\nsource: https://example.org/37\n---\n\n小遠跑了。\n\n他有3本書。")
	for _, id := range ids {
		o.Entry = id
		run(t, o, "prepare", id, false)
		draft := "# Run\n\nLittle Yuan ran.\n\nHe had three books."
		if id == "0037" {
			draft = "---\ntitle: Afterword\nauthor: Xiao Wang\n---\n\nThe boy ran.\n\nHe had three books."
		}
		put(t, "out/test/"+id+"/en.md", draft)
		run(t, o, "submit", "Submitted", false)
	}
	o.Entry, o.Next = "", true
	return o
}

// decisionToken reads only the token for coordinated review, never a manual fingerprint.
func decisionToken(t *testing.T, result string) string {
	t.Helper()
	_, tail, ok := strings.Cut(result, "Decision: ")
	token, _, _ := strings.Cut(tail, "\n")
	if !ok || token == "" {
		t.Fatalf("no decision in %s", result)
	}
	return token
}

// TestCoordinatedReview checks coverage, both headers, current diagnostics and explicit acceptance.
func TestCoordinatedReview(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Limit = 1
	o.Entry, o.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
	if !strings.HasPrefix(o.Checkpoint, "Through 1: ") {
		t.Fatal(o.Checkpoint)
	}
	o.Checkpoint = lastThrough(t, turn(t, o, "review"))
	result := turn(t, o, "review")
	for _, want := range []string{
		"Entry: 0037", "zh-Hant:", "後記", "小王", "en:", "Afterword", "Xiao Wang",
		"Review block 1: check 小遠 → Little Yuan", "小遠跑了。", "The boy ran.", "\n" + o.Checkpoint + "\n",
	} {
		if !strings.Contains(result, want) {
			t.Fatalf("missing %q in %s", want, result)
		}
	}
	if strings.Count(result, "author-note") != 2 || strings.Count(result, "https://example.org/37") != 2 {
		t.Fatalf("missing inherited metadata: %s", result)
	}
	o.Checkpoint, o.Approve = "", decisionToken(t, result)
	run(t, o, "status", "Pending findings: 1", false)
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | nickname |\n")
	run(t, o, "review", "stale", true)
	run(t, o, "status", "Pending findings: 1", false)
	idle := o
	idle.Entry, idle.Approve = "", ""
	refreshed := turn(t, idle, "review")
	if !strings.Contains(refreshed, "Yuanzi") || decisionToken(t, refreshed) == o.Approve {
		t.Fatal(refreshed)
	}
	o.Approve = decisionToken(t, refreshed)
	run(t, o, "review", "Approved 0037", false)
	run(t, idle, "status", "Pending findings: 0", false)
	run(t, idle, "status", "Validated locally: 1", false)
	run(t, idle, "review", "No work", false)
}

// TestCoordinatedReadAhead keeps corrections and approvals ordered while another draft is readable.
func TestCoordinatedReadAhead(t *testing.T) {
	o := reviewQueue(t, "0037", "0038")
	active := o
	active.Entry, active.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
	active.Request, active.Checkpoint = decisionToken(t, turn(t, active, "review")), ""
	active.Findings = []string{"1=Use the name"}
	later := turn(t, active, "review")
	if !strings.Contains(later, "Requested corrections for 0037") || !strings.Contains(later, "Entry: 0038") {
		t.Fatal(later)
	}
	first := active
	first.Approve, first.Request, first.Findings = first.Request, "", nil
	run(t, first, "review", "corrections", true)
	active = o
	active.Entry, active.Checkpoint = "0038", lastThrough(t, later)
	run(t, active, "review", "No work", false)
	run(t, o, "status", "Validated locally: 0", false)
	active.Checkpoint, active.Approve = "", first.Approve
	run(t, active, "review", "0037", true)
	writer := o
	writer.Next, writer.Entry = false, "0037"
	run(t, writer, "submit", "Use the name", false)
	put(t, "out/test/0037/en.md", "# Afterword\n\nLittle Yuan ran.\n\nHe had three books.")
	run(t, writer, "submit", "Submitted", false)
	changed := turn(t, o, "review")
	if !strings.Contains(changed, "Changed [1]") {
		t.Fatal(changed)
	}
	first.Approve, first.Checkpoint = "", lastThrough(t, changed)
	first.Approve, first.Checkpoint = decisionToken(t, turn(t, first, "review")), ""
	next := turn(t, first, "review")
	if !strings.Contains(next, "Approved 0037") || !strings.Contains(next, "Entry: 0038") {
		t.Fatal(next)
	}
	active.Approve = decisionToken(t, next)
	if err := os.Remove("out/test/0037/bilingual.review"); err != nil {
		t.Fatal(err)
	}
	run(t, active, "review", "0037", true)
	run(t, first, "review", "Approved 0037", false)
	run(t, active, "review", "Approved 0038", false)
}

// TestCoordinatedDecisionGuards rejects stale inputs without accepting the pending diagnostics.
func TestCoordinatedDecisionGuards(t *testing.T) {
	for _, changed := range []string{"draft", "submission", "checkpoint", "pins", "full-read", "ambiguous"} {
		t.Run(changed, func(t *testing.T) {
			o := reviewQueue(t, "0037")
			o.Entry, o.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
			o.Approve, o.Checkpoint = decisionToken(t, turn(t, o, "review")), ""
			switch changed {
			case "draft":
				put(t, "out/test/0037/en.md", "---\ntitle: Afterword\nauthor: New\n---\n\nThe boy ran.\n\nHe had three books.")
				run(t, o, "submit", "Submitted", false)
			case "submission":
				put(t, "out/test/0037/submission", "changed")
			case "checkpoint":
				put(t, "out/test/0037/reader.checkpoint", "changed")
			case "pins":
				replaceSource(t, "0037", "# Changed\n\nOriginal")
			case "full-read":
				o.FullRead = true
			case "ambiguous":
				o.Request, o.Findings = o.Approve, []string{"1=Revise"}
			}
			run(t, o, "review", "", true)
			for _, name := range []string{"entry.accepted", "bilingual.review", "corrections"} {
				if _, err := os.Stat("out/test/0037/" + name); !os.IsNotExist(err) {
					t.Fatalf("unexpected %s after %s changed: %v", name, changed, err)
				}
			}
		})
	}
}

// TestCoordinatedRetitle requires fresh coverage after a requested heading correction.
func TestCoordinatedRetitle(t *testing.T) {
	o := fixture(t)
	run(t, o, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had three books.")
	o.Next = true
	request := o
	request.Entry, request.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
	request.Findings = []string{"0=Retitle"}
	run(t, request, "review", "Requested corrections", false)
	writer := o
	writer.Next, writer.Entry = false, "0037"
	run(t, writer, "submit", "0=Retitle", false)
	run(t, o, "review", "No work", false)
	put(t, "out/test/0037/en.md", "# Run\n\nLittle Yuan ran.\n\nHe had three books.")
	restart := turn(t, o, "review")
	if !strings.Contains(restart, "en: Run") || !strings.Contains(restart, "[1]") {
		t.Fatal(restart)
	}
	request.Checkpoint, request.Findings = lastThrough(t, restart), nil
	run(t, request, "review", "No work", false)
	run(t, writer, "submit", "Submitted", false)
	run(t, o, "review", "Decision: ", false)
}

// TestCoordinatedWait picks up a later draft during the same bounded decision call.
func TestCoordinatedWait(t *testing.T) {
	for _, action := range []string{"approve", "request"} {
		t.Run(action, func(t *testing.T) {
			o := reviewQueue(t, "0037")
			o.Entry = "0038"
			run(t, o, "prepare", "0038", false)
			o.Entry = ""
			o.Entry, o.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
			token := decisionToken(t, turn(t, o, "review"))
			o.Checkpoint, o.Wait = "", 3*time.Second
			want := "Approved 0037"
			if action == "approve" {
				o.Approve = token
			} else {
				o.Request, o.Findings = token, []string{"1=Use the name"}
				want = "Requested corrections for 0037"
			}
			synctest.Test(t, func(t *testing.T) {
				written := make(chan error, 1)
				go func() {
					time.Sleep(500 * time.Millisecond)
					written <- os.WriteFile("out/test/0038/en.md", []byte("# Run\n\nLittle Yuan ran."), 0o600)
				}()
				got := turn(t, o, "review")
				if err := <-written; err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(got, want) || !strings.Contains(got, "Entry: 0038") {
					t.Fatalf("missed next draft after %s: %s", action, got)
				}
			})
		})
	}
}
