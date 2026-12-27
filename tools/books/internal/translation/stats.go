package translation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// draftChunk measures one accepted append, independently of concurrent work.
type draftChunk struct {
	// Revision numbers superseded sources in drafting order. Zero is current.
	Revision int `json:"revision,omitempty"`
	// First is the first translated source block, numbered from one.
	First int `json:"first"`
	// Last is the final block supplied in this append.
	Last int `json:"last"`
	// Words counts whitespace-separated tokens in the new Markdown body.
	Words int `json:"words"`
	// Started records the display matched to this append. Older receipts lack it.
	Started time.Time `json:"started,omitzero"`
	// Elapsed spans range delivery through input receipt. Zero means unavailable.
	Elapsed time.Duration `json:"elapsed_ns"`
}

// startDrafting timestamps the latest display of the exact source and draft position.
func (w *workflow) startDrafting(id, at string) {
	record := at + "\n" + time.Now().UTC().Format(time.RFC3339Nano)
	if err := save(w.local(id, "drafting.start"), []byte(record)); err != nil {
		fmt.Fprintln(w.out, "Drafting start unavailable:", err)
	}
}

// draftChunks accepts only timing history bound to the supplied frozen receipt.
func (w *workflow) draftChunks(id string, frozen []byte) []draftChunk {
	data, err := os.ReadFile(w.local(id, "drafting"))
	if err != nil {
		return nil
	}
	body, ok := bytes.CutPrefix(data, []byte(digest(frozen)+"\n"))
	var chunks []draftChunk
	if !ok || json.Unmarshal(body, &chunks) != nil {
		return nil
	}
	for _, c := range chunks {
		if c.Revision < 0 || c.Revision > len(chunks) || c.First < 1 || c.Last < c.First || c.Words < 1 || c.Elapsed < 0 {
			return nil
		}
	}
	return chunks
}

// preserveDrafting moves measured appends into history after an explicit repair.
// A retry with an identical source leaves the active range and its clock alone.
func (w *workflow) preserveDrafting(id string, priorFrozen []byte) {
	frozen, err := os.ReadFile(w.local(id, "frozen"))
	if err != nil || bytes.Equal(frozen, priorFrozen) {
		return
	}
	if err := os.Remove(w.local(id, "drafting.start")); err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(w.out, "Could not retire drafting start:", err)
	}
	var chunks []draftChunk
	if bytes.HasPrefix(priorFrozen, []byte(w.base(id))) {
		chunks = w.draftChunks(id, priorFrozen)
	}
	// A restored source must not revive a receipt from an interrupted restage.
	// Replace such a receipt with empty history when no prior work can be verified.
	if len(chunks) == 0 && len(w.draftChunks(id, frozen)) == 0 {
		return
	}
	revision := 1
	for i, c := range chunks {
		if c.Revision == 0 {
			chunks[i].Revision = revision
		} else {
			revision = c.Revision + 1
		}
	}
	w.saveDrafting(id, frozen, chunks)
}

// recordDrafting keeps timing optional so an unmeasured append remains recoverable.
func (w *workflow) recordDrafting(u update, received time.Time) {
	if data, err := os.ReadFile(w.local(u.id, "drafting.start")); err == nil {
		at, stamp, _ := strings.Cut(string(data), "\n")
		start, err := time.Parse(time.RFC3339Nano, stamp)
		if at == w.At && err == nil && !start.IsZero() && received.After(start) {
			u.chunk.Started = start
			u.chunk.Elapsed = received.Sub(start)
		}
	}
	frozen := []byte(w.sourceRecord(u.id, u.raw))
	chunks := w.draftChunks(u.id, frozen)
	for len(chunks) > 0 && chunks[len(chunks)-1].Revision == 0 && chunks[len(chunks)-1].Last >= u.chunk.First {
		chunks = chunks[:len(chunks)-1]
	}
	w.saveDrafting(u.id, frozen, append(chunks, u.chunk))
}

// saveDrafting replaces only the optional measurements for this source.
func (w *workflow) saveDrafting(id string, frozen []byte, chunks []draftChunk) {
	data, err := json.Marshal(chunks)
	if err == nil {
		err = save(w.local(id, "drafting"), append([]byte(digest(frozen)+"\n"), data...))
	}
	if err != nil {
		fmt.Fprintln(w.out, "Drafting timing unavailable:", err)
	}
}

// showDrafting reports range speeds and returns the first measured opening range.
func (w *workflow) showDrafting(id string) time.Time {
	frozen, err := os.ReadFile(w.local(id, "frozen"))
	chunks := w.draftChunks(id, frozen)
	if err != nil || len(chunks) == 0 {
		fmt.Fprintln(w.out, id, "drafting unavailable")
		return time.Time{}
	}
	for _, c := range chunks {
		if c.Revision > 0 {
			fmt.Fprintf(w.out, "%s superseded drafting revision=%d", id, c.Revision)
		} else {
			fmt.Fprintf(w.out, "%s drafting", id)
		}
		fmt.Fprintf(w.out, " blocks=%d-%d words=%d", c.First, c.Last, c.Words)
		if c.Elapsed <= 0 {
			fmt.Fprintln(w.out, " elapsed=unavailable wpm=unavailable")
			continue
		}
		elapsed := c.Elapsed
		if elapsed >= time.Millisecond {
			elapsed = elapsed.Round(time.Millisecond)
		}
		fmt.Fprintf(w.out, " elapsed=%s wpm=%.1f\n", elapsed, float64(c.Words)/c.Elapsed.Minutes())
	}
	if chunks[len(chunks)-1].Revision != 0 {
		fmt.Fprintln(w.out, id, "drafting unavailable")
	}
	if chunks[0].First != 1 || chunks[0].Elapsed <= 0 {
		return time.Time{}
	}
	return chunks[0].Started
}

// correctionHistory counts accepted findings for one source without retaining old prose.
type correctionHistory struct {
	// Requests includes follow-ups but excludes retries of a pending finding.
	Requests int `json:"requests"`
	// Positions maps each requested block to its initial wording digest. Zero is the title.
	Positions map[int]string `json:"positions"`
}

// valid distinguishes a fresh, measured zero from incomplete or inconsistent counts.
func (h *correctionHistory) valid(saved int) bool {
	if h == nil || h.Positions == nil {
		return false
	}
	if saved == 0 {
		return h.Requests == 0 && len(h.Positions) == 0
	}
	return len(h.Positions) > 0 && h.Requests >= saved && h.Requests >= len(h.Positions)
}

// add records only new findings appended to the active queue.
func (h *correctionHistory) add(edits []edit) {
	h.Requests += len(edits)
	for _, e := range edits {
		if _, seen := h.Positions[e.Block]; !seen {
			h.Positions[e.Block] = e.Digest
		}
	}
}

// correctionTotals sums distinct positions within each measured entry.
type correctionTotals struct {
	// entries counts source-bound histories with readable drafts.
	entries int
	// requests includes both paragraph and title findings.
	requests int
	// paragraphs counts unique requested body blocks.
	paragraphs int
	// edited counts requested blocks whose wording differs from the first request.
	edited int
	// titles counts entries with requests for block zero.
	titles int
	// retitled counts requested titles that changed.
	retitled int
}

// collect compares recorded requests to the matching draft. Neither the last
// outstanding list nor a reader checkpoint establishes an edit history.
func (c *correctionTotals) collect(w *workflow, id string) {
	source, err := w.stagedSource(id)
	if err != nil {
		return
	}
	data, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return
	}
	doc, err := parse(data)
	if err != nil {
		return
	}
	lines := blocks.Split(doc.body, -1)
	queue, err := w.readCorrections(id, source, doc.Title, lines)
	h := queue.History
	if err != nil || h == nil {
		return
	}
	var edited int
	for block, original := range h.Positions {
		if block < 0 || block > len(lines) || original == "" {
			return
		}
		if block > 0 && digest([]byte(lines[block-1])) != original {
			edited++
		}
	}
	c.entries++
	c.requests += h.Requests
	c.paragraphs += len(h.Positions)
	c.edited += edited
	if title, ok := h.Positions[0]; ok {
		c.paragraphs--
		c.titles++
		if digest([]byte(doc.Title)) != title {
			c.retitled++
		}
	}
}

// entryStats keeps local handoffs scoped to one revision. Approval times apply
// to the base being edited or the exact pair published from this workspace.
func (w *workflow) entryStats(id string, stages []string, totals *correctionTotals) (map[string]time.Time, error) {
	stamps := make(map[string]time.Time, len(stages))
	local, err := w.localRevision(id)
	if err != nil {
		return stamps, nil
	}
	pair := local.pair(id)
	base := local.base(id)
	current := base == w.base(id) || pair.fingerprint != "" &&
		digest(pair.source) == w.pin(id, w.From) && digest(pair.target) == w.pin(id, w.To)
	if current {
		totals.collect(local, id)
	}
	for _, stage := range stages {
		path := w.local(id, stage)
		if stage == "bilingual.review" {
			if !current || !local.approved(id, pair) {
				continue
			}
		} else {
			data, err := os.ReadFile(path)
			if err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("read %s: %w", path, err)
			}
			body, ok := bytes.CutPrefix(data, []byte(base))
			if !ok {
				continue
			}
			if stage == "first.approval" {
				if current {
					stamps[stage], _ = time.Parse(time.RFC3339Nano, string(body))
				}
				continue
			}
		}
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read time for %s: %w", path, err)
		}
		stamps[stage] = info.ModTime()
	}
	return stamps, nil
}

// stats reports observed file times without treating concurrent stages as active agent time.
func (w *workflow) stats() error {
	if w.Entry == "" || w.Limit < 1 {
		return fmt.Errorf("stats requires --entry and positive --limit")
	}
	var start, end time.Time
	var firstRange, lastSubmission, lastApproval time.Time
	var submittedID, approvedID string
	var totals correctionTotals
	submissions, approvals := true, true
	stages := []string{"frozen", "chunk", "first.submission", "submission", "reader.checkpoint", "review", "first.approval", "bilingual.review"}
	remaining := w.Limit
	for _, id := range w.ids {
		if id < w.Entry {
			continue
		}
		if remaining == 0 {
			break
		}
		remaining--
		fmt.Fprintf(w.out, "%s", id)
		stamps, err := w.entryStats(id, stages, &totals)
		if err != nil {
			return fmt.Errorf("read stage times for %s: %w", id, err)
		}
		submitted, approved := stamps["first.submission"], stamps["bilingual.review"]
		submissions = submissions && !submitted.IsZero()
		approvals = approvals && !approved.IsZero() && !approved.Before(submitted)
		if submitted.After(lastSubmission) {
			lastSubmission, submittedID = submitted, id
		}
		if approved.After(lastApproval) {
			lastApproval, approvedID = approved, id
		}
		for _, stage := range stages {
			stamp := stamps[stage]
			if stamp.IsZero() {
				fmt.Fprintf(w.out, " %s=unavailable", stage)
				continue
			}
			if start.IsZero() || stamp.Before(start) {
				start = stamp
			}
			if stamp.After(end) {
				end = stamp
			}
			fmt.Fprintf(w.out, " %s=%s", stage, stamp.UTC().Format(time.RFC3339))
		}
		for _, delta := range [][3]string{
			{"prepare_to_submit", "frozen", "first.submission"},
			{"last_submit_to_validation", "submission", "review"},
			{"submit_to_first_approval", "first.submission", "first.approval"},
			{"submit_to_approval", "first.submission", "bilingual.review"},
			{"first_to_latest_approval", "first.approval", "bilingual.review"},
		} {
			a, b := stamps[delta[1]], stamps[delta[2]]
			if !a.IsZero() && !b.Before(a) {
				fmt.Fprintf(w.out, " %s=%s", delta[0], b.Sub(a).Round(time.Second))
			}
		}
		fmt.Fprintln(w.out)
		w.showBlindTimings(id)
		started := w.showDrafting(id)
		if id == w.Entry && !started.After(submitted) {
			firstRange = started
		}
	}
	if start.IsZero() {
		return fmt.Errorf("no local timing data")
	}
	if totals.entries > 0 {
		fmt.Fprintf(w.out, "correction_requests=%d requested_positions=%d edited_positions=%d requested_titles=%d edited_titles=%d",
			totals.requests, totals.paragraphs, totals.edited, totals.titles, totals.retitled)
	} else {
		fmt.Fprint(w.out, "correction_requests=unavailable requested_positions=unavailable edited_positions=unavailable")
	}
	fmt.Fprintf(w.out, " entries_with_history=%d/%d\n", totals.entries, w.Limit)
	fmt.Fprintln(w.out, "Observed span:", end.Sub(start).Round(time.Second))
	submissions = submissions && remaining == 0
	if submissions && !firstRange.IsZero() {
		fmt.Fprintln(w.out, "Translation to last initial submission:", lastSubmission.Sub(firstRange).Round(time.Second))
	} else {
		fmt.Fprintln(w.out, "Translation to last initial submission: unavailable")
	}
	if submissions && approvals {
		fmt.Fprintf(w.out, "Final review wait: %s (%s to %s)\n", lastApproval.Sub(lastSubmission).Round(time.Second), submittedID, approvedID)
	} else {
		fmt.Fprintln(w.out, "Final review wait: unavailable")
	}
	if w.StartTime != "" || w.EndTime != "" {
		if w.StartTime == "" || w.EndTime == "" {
			return fmt.Errorf("supply both --start-time and --end-time")
		}
		var err error
		start, err = time.Parse(time.RFC3339, w.StartTime)
		if err != nil {
			return fmt.Errorf("parse --start-time: %w", err)
		}
		end, err = time.Parse(time.RFC3339, w.EndTime)
		if err != nil {
			return fmt.Errorf("parse --end-time: %w", err)
		}
		if !end.After(start) {
			return fmt.Errorf("--end-time must be after --start-time")
		}
		fmt.Fprintln(w.out, "Selected span:", end.Sub(start))
	}
	if w.EndTime != "" && approvals && remaining == 0 && !lastApproval.Before(start) && !lastApproval.After(end) {
		fmt.Fprintln(w.out, "Approval to selected end:", end.Sub(lastApproval).Round(time.Second))
	} else {
		fmt.Fprintln(w.out, "Approval to selected end: unavailable")
	}
	if err := w.showUsage(start, end); err != nil {
		return fmt.Errorf("measure sessions: %w", err)
	}
	return nil
}

// showBlindTimings includes earlier decisions on the same base after reapproval.
// Timing evidence is advisory and never changes the review queue.
func (w *workflow) showBlindTimings(id string) {
	dir := w.local(id, "samples")
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return
	}
	base, baseErr := os.ReadFile(w.local(id, "base"))
	if err != nil || baseErr != nil {
		fmt.Fprintln(w.out, id, "blind_to_reviewer=unavailable")
		return
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".md.json") {
			continue
		}
		raw, err := os.ReadFile(w.local(id, "samples/"+file.Name()))
		var f blindObjection
		if err != nil || json.Unmarshal(raw, &f) != nil {
			fmt.Fprintln(w.out, id, "blind_to_reviewer=unavailable")
			continue
		}
		if f.Base != digest(base) {
			continue
		}
		if f.Raised.IsZero() || f.Resolved.Before(f.Raised) || (f.Decision != "reopened" && f.Decision != "dismissed") {
			fmt.Fprintln(w.out, id, "blind_to_reviewer=unavailable")
			continue
		}
		fmt.Fprintf(w.out, "%s blind_to_reviewer=%s decision=%s findings=%d\n", id, f.Resolved.Sub(f.Raised).Round(time.Millisecond), f.Decision, len(f.Findings))
	}
}
