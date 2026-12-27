package translation

import (
	"encoding/json"
	"io"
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
	second := turn(t, o, "review")
	if strings.Contains(second, o.Checkpoint) || strings.Count(second, "Through ") != 1 {
		t.Errorf("repeated the previous checkpoint in %s", second)
	}
	o.Checkpoint = lastThrough(t, second)
	result := turn(t, o, "review")
	if strings.Count(result, o.Checkpoint) != 1 {
		t.Errorf("expected one final checkpoint in %s", result)
	}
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

// TestReopenApproval sends a blind finding through normal corrections before publication.
func TestReopenApproval(t *testing.T) {
	queue := reviewQueue(t, "0037")
	decide := queue
	decide.Entry, decide.Checkpoint = "0037", lastThrough(t, turn(t, queue, "review"))
	decide.Approve, decide.Checkpoint = decisionToken(t, turn(t, decide, "review")), ""
	run(t, decide, "review", "Approved", false)
	first, err := os.Stat("out/test/0037/bilingual.review")
	if err != nil {
		t.Fatal(err)
	}
	firstTime := first.ModTime().UTC()
	stats := queue
	stats.Next, stats.Entry, stats.Limit = false, "0037", 1

	request := queue
	request.Next, request.Entry = false, "0037"
	_, key, _ := strings.Cut(turn(t, request, "review"), "Fingerprint: ")
	request.Request = strings.TrimSpace(key)
	request.Findings = []string{"1=Use the name"}
	run(t, request, "review", "fingerprint", true)
	request.Reopen = true
	combined := request
	combined.Next = true
	run(t, combined, "review", "manual review", true)
	stale := request
	stale.Request = "old"
	run(t, stale, "review", "fingerprint", true)
	bad := request
	bad.Findings = []string{"9=No such block"}
	run(t, bad, "review", "block", true)
	run(t, queue, "review", "No work", false)
	writer := queue
	writer.Next, writer.Role = false, "translator"
	synctest.Test(t, func(t *testing.T) {
		wait := writer
		wait.Wait = 3 * time.Second
		reopened := make(chan error, 1)
		go func() {
			time.Sleep(500 * time.Millisecond)
			reopened <- Run(t.Context(), io.Discard, "review", request)
		}()
		got := turn(t, wait, "next")
		if err := <-reopened; err != nil {
			t.Fatal(err)
		}
		writer.Fixes = []string{replacement(t, got, "0037:1", "Little Yuan ran.")}
	})
	run(t, decide, "review", "corrections", true)
	firstStamp := "first.approval=" + firstTime.Format(time.RFC3339)
	run(t, stats, "stats", firstStamp+" bilingual.review=unavailable", false)
	run(t, writer, "advance", "Submitted", false)
	changed := turn(t, queue, "review")
	if !strings.Contains(changed, "Changed [1]") {
		t.Fatal(changed)
	}
	decide.Checkpoint, decide.Approve = lastThrough(t, changed), ""
	decide.Approve, decide.Checkpoint = decisionToken(t, turn(t, decide, "review")), ""
	run(t, decide, "review", "Approved", false)
	run(t, request, "review", "fingerprint", true)
	submitted, latest := firstTime.Add(-time.Minute), firstTime.Add(2*time.Minute)
	for name, instant := range map[string]time.Time{"first.submission": submitted, "bilingual.review": latest} {
		if err := os.Chtimes("out/test/0037/"+name, instant, instant); err != nil {
			t.Fatal(err)
		}
	}
	report := turn(t, stats, "stats")
	for _, want := range []string{
		firstStamp, "bilingual.review=" + latest.Format(time.RFC3339),
		"submit_to_first_approval=1m0s", "submit_to_approval=3m0s", "first_to_latest_approval=2m0s",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("missing %q in %s", want, report)
		}
	}
	manifest := groupFile(t, "books/story/files.json")
	pin := digest([]byte(groupFile(t, "out/test/0037/ready.md")))
	put(t, "books/story/files.json", strings.Replace(manifest, `"integrity":{`, `"integrity":{"0037/en.md":"`+pin+`",`, 1))
	run(t, request, "review", "unpublished", true)
	if published := turn(t, stats, "stats"); published != report {
		t.Fatalf("publication changed timings: %s", published)
	}
	const current = "out/test/0037/bilingual.review"
	if err := os.Rename(current, current+".saved"); err != nil {
		t.Fatal(err)
	}
	run(t, stats, "stats", firstStamp+" bilingual.review=unavailable", false)
	if err := os.Rename(current+".saved", current); err != nil {
		t.Fatal(err)
	}
	run(t, stats, "prepare", "0037", false)
	run(t, stats, "stats", "first.approval=unavailable bilingual.review=unavailable", false)
	stats.Accept = true
	run(t, stats, "validate", "0037", false)
	approve(t, stats, stats.Entry)
	run(t, stats, "stats", "first_to_latest_approval=0s", false)
}

// TestApprovalHistory keeps missing measurements distinct from a missing authorization.
func TestApprovalHistory(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Next, o.Entry, o.Limit, o.Accept = false, "0037", 1, true
	run(t, o, "validate", "0037", false)
	approve(t, o, o.Entry)
	if err := os.Remove("out/test/0037/first.approval"); err != nil {
		t.Fatal(err)
	}
	report := turn(t, o, "stats")
	if !strings.Contains(report, "first.approval=unavailable") || !strings.Contains(report, "submit_to_approval=") {
		t.Fatal(report)
	}
	key := approve(t, o, o.Entry)
	run(t, o, "stats", "first.approval=unavailable", false)
	reopen := o
	reopen.Reopen, reopen.Request = true, key
	reopen.Findings = []string{"1=Use the name"}
	run(t, reopen, "review", "Requested corrections", false)
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had three books.")
	run(t, o, "stats", "first.approval=unavailable bilingual.review=unavailable", false)
	run(t, o, "validate", "0037", false)
	approve(t, o, o.Entry)
	run(t, o, "stats", "first.approval=unavailable", false)
}

// TestLegacyManualEdit cannot recover a missing first timestamp from a new approval.
func TestLegacyManualEdit(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Next, o.Entry, o.Limit, o.Accept = false, "0037", 1, true
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	if err := os.Remove("out/test/0037/first.approval"); err != nil {
		t.Fatal(err)
	}
	put(t, "out/test/0037/en.md", "# Story\n\nLittle Yuan ran.\n\nHe had three books.")
	turn(t, o, "validate")
	approve(t, o, o.Entry)
	run(t, o, "stats", "first.approval=unavailable", false)
}

// TestFinalReviewWait finds the last approval even when it belongs to an earlier chapter.
func TestFinalReviewWait(t *testing.T) {
	o := reviewQueue(t, "0037", "0038")
	o.Next, o.Accept, o.Limit = false, true, 2
	for _, id := range []string{"0037", "0038"} {
		o.Entry = id
		turn(t, o, "validate")
		approve(t, o, id)
	}
	for path, seconds := range map[string]int64{
		"0037/first.submission": 5, "0037/bilingual.review": 98,
		"0038/first.submission": 30, "0038/bilingual.review": 47,
	} {
		stamp := time.Unix(seconds, 0)
		if err := os.Chtimes("out/test/"+path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	o.Entry = "0037"
	run(t, o, "stats", "Final review wait: 1m8s (0038 to 0037)", false)
	if err := os.Remove("out/test/0037/bilingual.review"); err != nil {
		t.Fatal(err)
	}
	run(t, o, "stats", "Final review wait: unavailable", false)
}

// TestReopenPending lets the reviewer act on a new diagnostic without accepting it.
func TestReopenPending(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Entry, o.Checkpoint = "0037", lastThrough(t, turn(t, o, "review"))
	o.Approve, o.Checkpoint = decisionToken(t, turn(t, o, "review")), ""
	run(t, o, "review", "Approved", false)
	put(t, "books/story/glossary.md", "| 小遠 | Yuanzi | nickname |\n")
	batch := o
	batch.Next, batch.Entry, batch.Approve, batch.Batch = false, "", "", true
	run(t, batch, "validate", "Yuanzi", false)
	o.Next, o.Approve = false, ""
	_, key, _ := strings.Cut(turn(t, o, "review"), "Fingerprint: ")
	o.Approve = strings.TrimSpace(key)
	run(t, o, "review", "pending findings", true)
	o.Reopen, o.Request, o.Approve = true, o.Approve, ""
	o.Findings = []string{"1=Use Yuanzi"}
	report := groupFile(t, "out/test/0037/entry.pending")
	put(t, "out/test/0037/entry.pending", "stale")
	run(t, o, "review", "missing validation", true)
	put(t, "out/test/0037/entry.pending", report)
	run(t, o, "review", "Requested corrections", false)
	batch.Batch, batch.Entry, batch.Limit, batch.Writer = false, "0037", 1, "./writer"
	run(t, batch, "publish", "pending findings", true)
	run(t, batch, "status", "Validated locally: 1", false)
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
			const corrections = "out/test/0037/corrections"
			before := groupFile(t, corrections)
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
			if groupFile(t, corrections) != before {
				t.Fatalf("changed corrections after %s changed", changed)
			}
			for _, name := range []string{"entry.accepted", "first.approval", "bilingual.review"} {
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

// repairSource is a correction with enough context on either side to check range selection.
const repairSource = "---\ntitle: T\nsource: https://example.org/37\n---\n\n甲\n\n乙\n\n丙改\n\n丁\n\n戊\n\n己\n\n庚"

// repairDraft covers the entire source, including text the reviewer may not yet have seen.
const repairDraft = "# Story\n\nOne\n\nTwo\n\nThree\n\nFour\n\nFive\n\nSix\n\nSeven"

// repairQueue confirms a prefix and returns separate reviewer and editor inputs.
func repairQueue(t *testing.T, count int) (Options, Options, string) {
	t.Helper()
	edit := fixture(t)
	edit.Entry = "0037"
	replaceSource(t, edit.Entry, strings.Replace(repairSource, "丙改", "丙", 1))
	run(t, edit, "prepare", edit.Entry, false)
	put(t, "out/test/0037/en.md", repairDraft)
	run(t, edit, "submit", "Submitted", false)
	queue := edit
	queue.Entry, queue.Next, queue.Limit = "", true, count
	first := queue
	first.Entry, first.Checkpoint = edit.Entry, lastThrough(t, turn(t, queue, "review"))
	result := turn(t, first, "review")
	edit.Input, edit.LocalRepair = "repair.md", true
	put(t, edit.Input, repairSource)
	return queue, edit, result
}

// TestReissuedCorrection distinguishes a repeated request from a different edit
// to the same block, even after the initial finding has left the active queue.
func TestReissuedCorrection(t *testing.T) {
	o := reviewQueue(t, "0037")
	o.Next, o.Role, o.Limit, o.Entry = false, "reviewer", 2, "0037"
	request := func(t *testing.T, findings ...string) {
		t.Helper()
		reader := o
		reader.Checkpoint = lastThrough(t, turn(t, reader, "next"))
		reader.Findings = findings
		run(t, reader, "next", "Requested corrections", false)
	}
	synctest.Test(t, func(t *testing.T) {
		first := time.Now().UTC().Format(time.RFC3339Nano)
		request(t, "1=Use the name", "0=Shorten")
		time.Sleep(time.Second)
		put(t, "out/test/0037/en.md", "# Afterword\n\nThe child ran.\n\nHe had three books.")
		request(t, "2=Prefer digits")
		time.Sleep(time.Second)
		put(t, "out/test/0037/en.md", "# Afterword\n\nThe child ran.\n\nHe had 3 books.")
		request(t, "1=Use the name", "1=Use sprinted")
		put(t, "out/test/0037/en.md", "# Note\n\nThe child ran.\n\nHe had 3 books.")
		o.Role, o.Limit = "translator", 1
		next := turn(t, o, "next")
		if !strings.Contains(next, "1=Use the name") || !strings.Contains(next, "1=Use sprinted") {
			t.Fatalf("reissuing a finding must still request the edit: %s", next)
		}
		stats := turn(t, o, "stats")
		for _, want := range []string{
			"0037 corrections requests=4 retries=1",
			"0037 correction_time=" + first + " requests=2",
			"0037 correction_time=" + time.Now().UTC().Format(time.RFC3339Nano) + " requests=1",
			"correction_requests=4 requested_positions=2 edited_positions=2 requested_titles=1 edited_titles=1 entries_with_history=1/1 correction_retries=1",
		} {
			if !strings.Contains(stats, want) {
				t.Errorf("missing %q in %s", want, stats)
			}
		}
	})
}

// TestCorrectionRevisionSnapshot prevents unrelated replacement text from
// being counted as an edit to a pending finding on an earlier source.
func TestCorrectionRevisionSnapshot(t *testing.T) {
	queue, repair, through := repairQueue(t, 7)
	queue.Entry, queue.Request = "0037", decisionToken(t, through)
	queue.Findings = []string{"0=Retitle", "6=Clarify"}
	run(t, queue, "review", "Requested corrections", false)
	repair.LocalRepair = false
	put(t, repair.Input, strings.Replace(repairSource, "\n\n己\n\n庚", "", 1))
	run(t, repair, "prepare", "Revisit 2 prior corrections", false)
	put(t, "out/test/0037/en.md", "# Shorter\n\nOne\n\nTwo\n\nThree\n\nFour\n\nFive")
	repair.Limit = 1
	stats := turn(t, repair, "stats")
	for _, want := range []string{
		"0037 superseded corrections revision=1 requests=2 positions=1 edited=0 title_requested=true title_edited=false",
		"0037 current corrections revision=2 requests=0 positions=0 edited=0 title_requested=false title_edited=false",
		"correction_requests=2 requested_positions=1 edited_positions=0 requested_titles=1 edited_titles=0",
	} {
		if !strings.Contains(stats, want) {
			t.Errorf("missing %q in %s", want, stats)
		}
	}
	put(t, repair.Input, repairSource)
	run(t, repair, "prepare", "0037", false)
	run(t, repair, "stats", "0037 superseded corrections revision=2 requests=0", false)
	run(t, repair, "stats", "correction_requests=2 requested_positions=1 edited_positions=0 requested_titles=1 edited_titles=0", false)
}

// TestInterruptedCorrectionRepair stops after replacing the source, before
// installing its queue. A retry can only use intact, matching evidence.
func TestInterruptedCorrectionRepair(t *testing.T) {
	for _, mode := range []string{"complete", "legacy freeze", "missing", "corrupt", "different source", "changed queue", "changed freeze"} {
		t.Run(mode, func(t *testing.T) {
			queue, repair, result := repairQueue(t, 7)
			queue.Entry, queue.Request, queue.Findings = repair.Entry, decisionToken(t, result), []string{"1=Use first", "2=Spell out"}
			run(t, queue, "review", "Requested corrections", false)
			const dir = "out/test/0037/"
			put(t, dir+"en.md", strings.Replace(repairDraft, "One", "First", 1))
			repair.LocalRepair = false
			w := workflow{Options: repair, out: io.Discard}
			if err := json.Unmarshal([]byte(groupFile(t, "books/story/files.json")), &w.pins); err != nil {
				t.Fatal(err)
			}
			src, err := parse([]byte(repairSource))
			if err != nil {
				t.Fatal(err)
			}
			staged := src.markdown()
			if err := w.stageRepair(repair.Entry, staged, []byte(groupFile(t, dir+"frozen"))); err != nil {
				t.Fatal(err)
			}
			if mode == "legacy freeze" {
				if err := os.Remove(dir + "frozen"); err != nil {
					t.Fatal(err)
				}
				put(t, dir+"correction", w.base(repair.Entry)+digest([]byte(groupFile(t, dir+"source.md"))))
			}
			if _, err := w.stagedCorrections(repair.Entry, staged, false); err != nil {
				t.Fatal(err)
			}
			put(t, dir+"correction", w.base(repair.Entry)+digest(staged))
			put(t, dir+"source.md", string(staged))
			switch mode {
			case "missing":
				if err := os.Remove(dir + "corrections.pending"); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			case "corrupt":
				pending := groupFile(t, dir+"corrections.pending")
				put(t, dir+"corrections.pending", strings.Replace(pending, "2=Spell out", "2=Altered", 1))
			case "different source":
				put(t, repair.Input, strings.Replace(repairSource, "丙改", "丙另", 1))
			case "changed queue":
				put(t, dir+"corrections", groupFile(t, dir+"corrections")+"\n")
			case "changed freeze":
				put(t, dir+"frozen", "broken")
			}
			run(t, repair, "prepare", "0037", false)
			if _, err := os.Stat(dir + "corrections.pending"); !os.IsNotExist(err) {
				t.Fatalf("recovery receipt not retired: %v", err)
			}
			run(t, repair, "prepare", "0037", false)
			repair.Limit = 1
			stats := turn(t, repair, "stats")
			if mode != "complete" && mode != "legacy freeze" {
				if !strings.Contains(stats, "correction_requests=unavailable") {
					t.Fatal(stats)
				}
				return
			}
			if !strings.Contains(stats, "correction_requests=2 requested_positions=2 edited_positions=1") ||
				strings.Count(stats, "superseded corrections revision=") != 1 {
				t.Fatal(stats)
			}
			checkRetiredFinding(t, repair, "2=Spell out")
		})
	}
}

// checkRetiredFinding reads an editor's archived message and checks that it
// cannot become active feedback for the translator on the repaired source.
func checkRetiredFinding(t *testing.T, repair Options, want string) {
	t.Helper()
	_, body, _ := strings.Cut(groupFile(t, "out/test/0037/corrections"), "{")
	var receipt struct {
		// Previous contains the measurements retained for each older source.
		Previous []struct {
			// Unresolved holds editorial messages to revisit on a full read.
			Unresolved []edit
		}
	}
	if err := json.Unmarshal([]byte("{"+body), &receipt); err != nil {
		t.Fatal(err)
	}
	if len(receipt.Previous) == 0 || len(receipt.Previous[0].Unresolved) != 1 ||
		receipt.Previous[0].Unresolved[0].Finding != want {
		t.Fatalf("missing archived finding %q: %+v", want, receipt)
	}
	repair.Input = ""
	if response := turn(t, repair, "submit"); strings.Contains(response, want) {
		t.Fatal(response)
	}
}

// TestSupersededFindings retains pending instructions through later repairs,
// including when an older queue did not yet measure requests.
func TestSupersededFindings(t *testing.T) {
	for _, mode := range []string{"measured", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			queue, repair, result := repairQueue(t, 7)
			const dir = "out/test/0037/"
			if mode == "legacy" {
				header := groupFile(t, dir+"base") + digest([]byte(groupFile(t, dir+"source.md"))) + "\n"
				put(t, dir+"corrections", header+`[{"block":1,"digest":"`+digest([]byte("One"))+`","finding":"1=Clarify"}]`)
			} else {
				queue.Entry, queue.Request, queue.Findings = repair.Entry, decisionToken(t, result), []string{"1=Clarify"}
				run(t, queue, "review", "Requested corrections", false)
			}
			repair.LocalRepair, repair.Limit = false, 1
			run(t, repair, "prepare", "Revisit 1 prior corrections", false)
			put(t, repair.Input, strings.Replace(repairSource, "丙改", "丙另", 1))
			run(t, repair, "prepare", "0037", false)
			checkRetiredFinding(t, repair, "1=Clarify")
			if mode == "legacy" {
				run(t, repair, "stats", "correction_requests=unavailable", false)
			}
		})
	}
}

// TestMissingRepairHistory keeps unknown counts distinct from measured zero.
func TestMissingRepairHistory(t *testing.T) {
	for _, missing := range []bool{false, true} {
		_, repair, _ := repairQueue(t, 7)
		if missing {
			if err := os.Remove("out/test/0037/corrections"); err != nil {
				t.Fatal(err)
			}
		}
		run(t, repair, "prepare", "0037", false)
		repair.Limit, repair.LocalRepair = 1, false
		if missing {
			run(t, repair, "stats", "correction_requests=unavailable", false)
		} else {
			run(t, repair, "stats", "correction_requests=0 requested_positions=0", false)
		}
	}
}

// TestRevertedCorrectionHistory refuses a receipt restored from an earlier
// source after its replacement was already frozen.
func TestRevertedCorrectionHistory(t *testing.T) {
	_, repair, _ := repairQueue(t, 7)
	run(t, repair, "prepare", "0037", false)
	const dir = "out/test/0037/"
	original, stale := groupFile(t, dir+"source.md"), groupFile(t, dir+"corrections")
	put(t, repair.Input, strings.Replace(original, "丙改", "丙另", 1))
	run(t, repair, "prepare", "0037", false)
	put(t, dir+"corrections", stale)
	put(t, repair.Input, original)
	repair.LocalRepair = false
	run(t, repair, "prepare", "0037", false)
	repair.Limit = 1
	run(t, repair, "stats", "correction_requests=unavailable", false)
}

// TestEarlierCorrectionReceipt keeps old aggregate counts while acknowledging
// the missing request times and retry coverage.
func TestEarlierCorrectionReceipt(t *testing.T) {
	_, repair, _ := repairQueue(t, 7)
	const dir = "out/test/0037/"
	header := groupFile(t, dir+"base") + digest([]byte(groupFile(t, dir+"source.md"))) + "\n"
	wording := digest([]byte("One"))
	put(t, dir+"corrections", header+`{"edits":[{"block":1,"digest":"`+wording+`","finding":"1=Clarify"}],`+
		`"history":{"requests":1,"positions":{"1":"`+wording+`"}}}`)
	put(t, "out/test/0037/en.md", strings.Replace(repairDraft, "One", "First", 1))
	run(t, repair, "prepare", "0037", false)
	repair.LocalRepair, repair.Limit = false, 1
	stats := turn(t, repair, "stats")
	if !strings.Contains(stats, "correction_requests=1 requested_positions=1 edited_positions=1") ||
		!strings.Contains(stats, "correction_retries=unavailable timed_requests=0/1") {
		t.Fatal(stats)
	}
}

// TestLocalRepair requires fresh confirmation and validation even when only the source changed.
func TestLocalRepair(t *testing.T) {
	queue, edit, result := repairQueue(t, 7)
	decision := queue
	decision.Entry, decision.Approve = edit.Entry, decisionToken(t, result)
	run(t, decision, "review", "Approved", false)
	run(t, edit, "prepare", "0037", false)
	run(t, queue, "status", "Validated locally: 0", false)
	stats := queue
	stats.Entry, stats.Limit = edit.Entry, 1
	afterRepair := turn(t, stats, "stats")
	if strings.Contains(afterRepair, "first.approval=unavailable") || !strings.Contains(afterRepair, "bilingual.review=unavailable") {
		t.Fatal(afterRepair)
	}
	run(t, decision, "review", "submission", true)
	edit.Input, edit.LocalRepair = "", false
	run(t, edit, "submit", "Submitted", false)
	out := turn(t, queue, "review")
	for _, want := range []string{"[2] 乙", "Changed [3]", "Source before: 丙\n", "Source after: 丙改", "Three", "[4] 丁"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
	if strings.Contains(out, "[1]") || strings.Contains(out, "[5]") || strings.Contains(out, "Decision:") {
		t.Fatal(out)
	}
	recovering := queue
	recovering.Recover = true
	if got := turn(t, recovering, "review"); got != out {
		t.Fatalf("source repair requires the full comparison: %s", got)
	}
	run(t, decision, "review", "checkpoint", true)
	confirm := queue
	confirm.Entry, confirm.Checkpoint = edit.Entry, lastThrough(t, out)
	fresh := decisionToken(t, turn(t, confirm, "review"))
	run(t, decision, "review", "stale decision", true)
	decision.Approve = fresh
	run(t, decision, "review", "Approved", false)
}

// TestLegacyApprovalRepair never dates a missing first approval from a later source repair.
func TestLegacyApprovalRepair(t *testing.T) {
	queue, edit, result := repairQueue(t, 7)
	queue.Entry, queue.Approve = edit.Entry, decisionToken(t, result)
	run(t, queue, "review", "Approved", false)
	if err := os.Remove("out/test/0037/first.approval"); err != nil {
		t.Fatal(err)
	}
	run(t, edit, "prepare", "0037", false)
	edit.Input, edit.LocalRepair, edit.Accept, edit.Limit = "", false, true, 1
	run(t, edit, "validate", "0037", false)
	approve(t, edit, edit.Entry)
	run(t, edit, "stats", "first.approval=unavailable", false)
}

// TestPartialLocalRepair keeps target edits and unread blocks visible without double counting context.
func TestPartialLocalRepair(t *testing.T) {
	queue, edit, unconfirmed := repairQueue(t, 5)
	run(t, edit, "prepare", "0037", false)
	put(t, "out/test/0037/en.md", strings.Replace(repairDraft, "Four", "Fourth", 1))
	stale := queue
	stale.Entry, stale.Checkpoint = edit.Entry, lastThrough(t, unconfirmed)
	run(t, stale, "review", "checkpoint", true)
	out := turn(t, queue, "review")
	for _, item := range []string{"[2]", "Changed [3]", "Changed [4]", "Before: Four", "After: Fourth", "[5]", "[6]", "[7]", "Through 7:"} {
		if strings.Count(out, item) != 1 {
			t.Fatalf("expected one %q in %s", item, out)
		}
	}
	if strings.Contains(out, "[1]") {
		t.Fatal(out)
	}
}

// TestLocalRepairFallback never reuses a damaged, incompatible or unrequested prefix.
func TestLocalRepairFallback(t *testing.T) {
	for _, change := range []string{"ordinary", "source metadata", "reordered", "inserted", "target title", "target moved", "reader.checkpoint", "frozen"} {
		t.Run(change, func(t *testing.T) {
			queue, edit, _ := repairQueue(t, 7)
			switch change {
			case "ordinary":
				edit.LocalRepair = false
			case "source metadata":
				put(t, edit.Input, strings.Replace(repairSource, "title: T", "title: T\nkind: author-note", 1))
			case "reordered":
				put(t, edit.Input, strings.Replace(repairSource, "甲\n\n乙", "乙\n\n甲", 1))
			case "inserted":
				put(t, edit.Input, repairSource+"\n\n辛")
			case "target title":
				put(t, "out/test/0037/en.md", strings.Replace(repairDraft, "Story", "New", 1))
			case "target moved":
				put(t, "out/test/0037/en.md", strings.Replace(repairDraft, "Three\n\nFour", "Four\n\nThree", 1))
			default:
				put(t, "out/test/0037/"+change, "broken")
			}
			run(t, edit, "prepare", "0037", false)
			run(t, queue, "review", "[1]", false)
		})
	}
}

// TestCancelLocalRepair invalidates an unconfirmed display even if the corrected bytes stay identical.
func TestCancelLocalRepair(t *testing.T) {
	queue, edit, _ := repairQueue(t, 7)
	run(t, edit, "prepare", "0037", false)
	confirm := queue
	confirm.Entry, confirm.Checkpoint = edit.Entry, lastThrough(t, turn(t, queue, "review"))
	edit.LocalRepair = false
	run(t, edit, "prepare", "0037", false)
	run(t, confirm, "review", "checkpoint", true)
	run(t, queue, "review", "[1] 甲", false)
}

// TestReopenLocalRepair requires a full reread when a confirmed local edit proves broader.
func TestReopenLocalRepair(t *testing.T) {
	queue, edit, _ := repairQueue(t, 7)
	run(t, edit, "prepare", "0037", false)
	writer := edit
	writer.Input, writer.LocalRepair = "", false
	run(t, writer, "submit", "Submitted", false)
	confirm := queue
	confirm.Entry, confirm.Checkpoint = edit.Entry, lastThrough(t, turn(t, queue, "review"))
	confirm.Approve, confirm.Checkpoint = decisionToken(t, turn(t, confirm, "review")), ""
	run(t, confirm, "review", "Approved", false)
	run(t, edit, "prepare", "0037", false)
	run(t, queue, "review", "No work", false)

	edit.LocalRepair = false
	run(t, edit, "prepare", "0037", false)
	run(t, queue, "status", "Validated locally: 0", false)
	run(t, confirm, "review", "submission", true)
	run(t, writer, "submit", "Submitted", false)
	run(t, confirm, "review", "checkpoint", true)
	full := turn(t, queue, "review")
	if !strings.Contains(full, "[1] 甲") || !strings.Contains(full, "[7] 庚") {
		t.Fatal(full)
	}
	confirm.Checkpoint, confirm.Approve = lastThrough(t, full), ""
	run(t, edit, "prepare", "0037", false)
	run(t, confirm, "review", "Decision:", false)
}

// TestLocalRepairPending refuses to lose an unresolved request on an otherwise unchanged block.
func TestLocalRepairPending(t *testing.T) {
	queue, edit, result := repairQueue(t, 7)
	queue.Entry, queue.Request, queue.Findings = edit.Entry, decisionToken(t, result), []string{"1=Still open"}
	run(t, queue, "review", "Requested corrections", false)
	run(t, edit, "prepare", "corrections", true)
	edit.LocalRepair, edit.Input = false, ""
	run(t, edit, "submit", "Still open", false)
}

// TestRevertedLocalRepair requires fresh confirmation even if the previous source is restored.
func TestRevertedLocalRepair(t *testing.T) {
	edit := fixture(t)
	edit.Entry, edit.Input = "0037", "repair.md"
	replaceSource(t, edit.Entry, strings.Replace(repairSource, "丙改", "丙", 1))
	put(t, edit.Input, repairSource)
	run(t, edit, "prepare", edit.Entry, false)
	put(t, "out/test/0037/en.md", repairDraft)
	writer := edit
	writer.Input = ""
	run(t, writer, "submit", "Submitted", false)
	queue := writer
	queue.Entry, queue.Next = "", true
	confirm := queue
	confirm.Entry, confirm.Checkpoint = edit.Entry, lastThrough(t, turn(t, queue, "review"))
	confirm.Approve, confirm.Checkpoint = decisionToken(t, turn(t, confirm, "review")), ""
	run(t, confirm, "review", "Approved", false)
	edit.LocalRepair = true
	put(t, edit.Input, strings.Replace(repairSource, "丙改", "丙另", 1))
	run(t, edit, "prepare", edit.Entry, false)
	put(t, edit.Input, repairSource)
	run(t, edit, "prepare", edit.Entry, false)
	run(t, queue, "status", "Validated locally: 0", false)
	run(t, writer, "submit", "Submitted", false)
	run(t, confirm, "review", "checkpoint", true)
	run(t, queue, "review", "[1] 甲", false)
}

// TestRecoverDisplay checks recovery after a range was displayed but not yet confirmed.
func TestRecoverDisplay(t *testing.T) {
	queue := reviewQueue(t, "0037")
	queue.Limit = 1
	first := turn(t, queue, "review")
	read := queue
	read.Entry, read.Checkpoint = "0037", lastThrough(t, first)
	second := turn(t, read, "review")
	if !strings.Contains(second, "[2] 他有3本書。") {
		t.Fatal(second)
	}
	// The writer fixes an earlier block while the reviewer is interrupted.
	put(t, "out/test/0037/en.md", "# Afterword\n\nLittle Yuan ran.\n\nHe had three books.")
	recovering := queue
	recovering.Recover = true
	result := turn(t, recovering, "review")
	if !strings.Contains(result, "Confirmed through 1") || !strings.Contains(result, "Unconfirmed blocks 2–2") ||
		lastThrough(t, result) != lastThrough(t, second) || strings.Contains(result, "He had three books.") {
		t.Fatal(result)
	}
	// The reader can replay if their summary retained no proof of the reading.
	replay := turn(t, queue, "review")
	if !strings.Contains(replay, "Changed [1]") || !strings.Contains(replay, "[2] 他有3本書。") {
		t.Fatal(replay)
	}
}

// TestRecoverRevision offers an exact interrupted revision without replaying its neighbors.
func TestRecoverRevision(t *testing.T) {
	check := func(t *testing.T, count int) {
		t.Helper()
		queue, writer, _ := repairQueue(t, count)
		writer.Input, writer.LocalRepair = "", false
		const path = "out/test/0037/en.md"
		draft := strings.NewReplacer("Two", "Second", "Four", "Fourth").Replace(repairDraft)
		put(t, path, draft)
		run(t, writer, "submit", "Submitted", false)
		shown := turn(t, queue, "review")
		for _, want := range []string{"[1] 甲", "Changed [2]", "[3] 丙", "Changed [4]", "[5] 戊"} {
			if strings.Count(shown, want) != 1 {
				t.Fatalf("expected one %q in %s", want, shown)
			}
		}
		if strings.Contains(shown, "[6] 己") != (count < 7) {
			t.Fatal(shown)
		}
		const checkpoint = "out/test/0037/reader.checkpoint"
		confirmed := groupFile(t, checkpoint)
		recovering := queue
		recovering.Recover = true
		offer := turn(t, recovering, "review")
		if lastThrough(t, offer) != lastThrough(t, shown) || !strings.Contains(offer, "Unconfirmed edits to blocks 2,4") ||
			strings.Contains(offer, "Unconfirmed blocks 6–7") != (count < 7) || strings.Contains(offer, "[") ||
			groupFile(t, checkpoint) != confirmed {
			t.Fatal(offer)
		}
		confirm := queue
		confirm.Entry, confirm.Checkpoint = writer.Entry, lastThrough(t, offer)
		token := decisionToken(t, turn(t, confirm, "review"))
		if _, err := os.Stat("out/test/0037/bilingual.review"); !os.IsNotExist(err) {
			t.Fatal("confirmation approved the revision", err)
		}
		confirm.Checkpoint, confirm.Approve = "", token
		run(t, confirm, "review", "Approved", false)
	}
	t.Run("with unread blocks", func(t *testing.T) { check(t, 5) })
	t.Run("edits only", func(t *testing.T) { check(t, 7) })
}

// TestRecoverChangedRevision requires a new read when a revision's context changed again.
func TestRecoverChangedRevision(t *testing.T) {
	queue, _, _ := repairQueue(t, 5)
	const path = "out/test/0037/en.md"
	revised := strings.Replace(repairDraft, "Two", "Second", 1)
	put(t, path, revised)
	shown := turn(t, queue, "review")
	put(t, path, strings.Replace(revised, "Three", "Third", 1))
	queue.Recover = true
	fresh := turn(t, queue, "review")
	if lastThrough(t, fresh) == lastThrough(t, shown) || !strings.Contains(fresh, "Changed [2]") ||
		!strings.Contains(fresh, "Changed [3]") || !strings.Contains(fresh, "[6] 己") {
		t.Fatal(fresh)
	}
	// The last display cannot stand in for missing evidence of earlier coverage.
	put(t, "out/test/0037/reader.checkpoint", "damaged")
	restart := turn(t, queue, "review")
	if !strings.Contains(restart, "[1] 甲") || !strings.Contains(restart, "[5] 戊") || strings.Contains(restart, "Unconfirmed") {
		t.Fatal(restart)
	}
}

// TestRecoverExplicitConfirmation preserves findings and never approves from a display.
func TestRecoverExplicitConfirmation(t *testing.T) {
	queue := reviewQueue(t, "0037")
	shown := turn(t, queue, "review")
	queue.Recover = true
	result := turn(t, queue, "review")
	if !strings.Contains(result, "Confirmed through 0") || !strings.Contains(result, "Unconfirmed blocks 1–2") ||
		lastThrough(t, result) != lastThrough(t, shown) || strings.Contains(result, "Decision:") {
		t.Fatal(result)
	}
	for _, name := range []string{"reader.checkpoint", "bilingual.review", "review"} {
		if _, err := os.Stat("out/test/0037/" + name); !os.IsNotExist(err) {
			t.Fatalf("recovery advanced %s: %v", name, err)
		}
	}
	queue.Entry, queue.Checkpoint = "0037", lastThrough(t, result)
	queue.Findings = []string{"1=Use the name"}
	run(t, queue, "review", "Requested corrections", false)
	queue.Entry, queue.Checkpoint, queue.Findings = "", "", nil
	run(t, queue, "review", "No work", false)
}

// TestRecoverStaleDisplay falls back to fresh text for uncertain evidence.
func TestRecoverStaleDisplay(t *testing.T) {
	for _, changed := range []string{"draft", "receipt", "title"} {
		t.Run(changed, func(t *testing.T) {
			queue := reviewQueue(t, "0037")
			previous := lastThrough(t, turn(t, queue, "review"))
			queue.Recover = true
			switch changed {
			case "draft":
				put(t, "out/test/0037/en.md", "# Afterword\n\nLittle Yuan ran.\n\nHe had three books.")
			case "receipt":
				put(t, "out/test/0037/reader.displayed", previous)
			case "title":
				put(t, "out/test/0037/en.md", "# New title\n\nThe boy ran.\n\nHe had three books.")
			}
			result := turn(t, queue, "review")
			if strings.Contains(result, "Unconfirmed blocks") || !strings.Contains(result, "[1] 小遠跑了。") {
				t.Fatal(result)
			}
		})
	}
}
