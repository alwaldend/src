package translation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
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
		fmt.Fprintf(w.out, " elapsed=%s wpm=%.1f", elapsed, float64(c.Words)/c.Elapsed.Minutes())
		if !c.Started.IsZero() {
			start := c.Started.UTC()
			fmt.Fprintf(w.out, " start=%s end=%s", start.Format(time.RFC3339Nano), start.Add(c.Elapsed).Format(time.RFC3339Nano))
		}
		fmt.Fprintln(w.out)
	}
	if chunks[len(chunks)-1].Revision != 0 {
		fmt.Fprintln(w.out, id, "drafting unavailable")
	}
	if chunks[0].First != 1 || chunks[0].Elapsed <= 0 {
		return time.Time{}
	}
	return chunks[0].Started
}

// correctionHistory counts findings on one source without retaining old prose.
type correctionHistory struct {
	// Requests includes new findings at previously reviewed positions.
	Requests int `json:"requests"`
	// Positions maps each requested block to its initial wording digest. Zero is the title.
	Positions map[int]string `json:"positions"`
	// Findings maps the digest of each numbered message to its first submission time.
	Findings map[string]time.Time `json:"findings,omitempty"`
	// Retries counts identical resends, including those against revised wording.
	Retries int `json:"retries,omitempty"`
}

// valid distinguishes a fresh, measured zero from incomplete or inconsistent counts.
func (h *correctionHistory) valid() bool {
	if h == nil || h.Positions == nil || h.Retries < 0 || h.Requests < len(h.Findings) ||
		h.Requests < len(h.Positions) || (h.Requests == 0) != (len(h.Positions) == 0) {
		return false
	}
	for block, original := range h.Positions {
		if block < 0 || original == "" {
			return false
		}
	}
	return h.Requests > 0 || h.Retries == 0
}

// add counts both duplicates in the active queue and findings reissued after
// changes to the draft. Only the queue uses the current wording to route edits.
func (h *correctionHistory) add(edits []edit, submitted int) {
	now := time.Now().UTC()
	h.Retries += submitted - len(edits)
	for _, e := range edits {
		key := digest([]byte(e.Finding))
		if _, repeated := h.Findings[key]; repeated {
			h.Retries++
			continue
		}
		h.Findings[key] = now
		h.Requests++
		if _, seen := h.Positions[e.Block]; !seen {
			h.Positions[e.Block] = e.Digest
		}
	}
}

// correctionRevision captures outcomes against the draft belonging to one
// source. A later source may have completely different paragraph numbering.
type correctionRevision struct {
	// Source identifies the reference on which these findings were made.
	Source string `json:"source"`
	// History retains initial digests and request evidence for this revision.
	History correctionHistory `json:"history"`
	// Edited lists requested positions changed before this source was replaced.
	Edited []int `json:"edited"`
	// Unresolved preserves messages for the full reread, outside the active queue.
	Unresolved []edit `json:"unresolved,omitempty"`
}

// correctionRevisions compares only current requests to current text. Old
// source revisions are measured once, while both source and draft are available.
func (w *workflow) correctionRevisions(id string, source []byte, repairing bool) []correctionRevision {
	data, err := os.ReadFile(w.local(id, w.To+".md"))
	// A repair before drafting can retain measured zero. Stats still require a draft.
	if err != nil && !(repairing && os.IsNotExist(err)) {
		return nil
	}
	var title string
	var lines []string
	if data != nil {
		doc, err := parse(data)
		if err != nil {
			return nil
		}
		title, lines = doc.Title, blocks.Split(doc.body, -1)
	}
	queue, err := w.readCorrections(id, source, title, lines)
	if err != nil {
		return nil
	}
	current := correctionRevision{Source: digest(source), Unresolved: queue.Edits}
	if queue.History == nil {
		if repairing && len(current.Unresolved) > 0 {
			// A legacy queue can carry messages without establishing totals.
			return append(queue.Previous, current)
		}
		return nil
	}
	if data == nil && queue.History.Requests > 0 {
		return nil
	}
	current.History, current.Edited = *queue.History, []int{}
	for block, original := range current.History.Positions {
		if block > len(lines) {
			return nil
		}
		wording := title
		if block > 0 {
			wording = lines[block-1]
		}
		if digest([]byte(wording)) != original {
			current.Edited = append(current.Edited, block)
		}
	}
	slices.Sort(current.Edited)
	return append(queue.Previous, current)
}

// correctionTotals sums distinct positions within each measured entry.
type correctionTotals struct {
	// entries counts source-bound histories with readable drafts.
	entries int
	// requests includes both paragraph and title findings.
	requests int
	// retries counts repeated submissions of the same numbered message.
	retries int
	// timed counts requests with a known first submission time.
	timed int
	// paragraphs counts unique requested body blocks.
	paragraphs int
	// edited counts requested blocks whose wording changed in any revision.
	edited int
	// titles counts entries with requests for block zero.
	titles int
	// retitled counts requested titles that changed.
	retitled int
}

// collect counts each requested position at most once per entry. A change in
// any revision contributes to that position's outcome.
func (c *correctionTotals) collect(w *workflow, id string) {
	source, err := w.stagedSource(id)
	if err != nil {
		return
	}
	revisions := w.correctionRevisions(id, source, false)
	if len(revisions) == 0 {
		return
	}
	positions := make(map[int]bool)
	edited := make(map[int]bool)
	var requests, retries int
	var times []time.Time
	for _, r := range revisions {
		h := r.History
		if r.Source == "" || !h.valid() || r.Edited == nil {
			return
		}
		requests += h.Requests
		retries += h.Retries
		for block := range h.Positions {
			positions[block] = true
		}
		for _, block := range r.Edited {
			if _, seen := h.Positions[block]; !seen {
				return
			}
			edited[block] = true
		}
		for _, at := range h.Findings {
			if !at.IsZero() {
				times = append(times, at)
			}
		}
	}
	c.entries++
	c.requests += requests
	c.retries += retries
	c.timed += len(times)
	if positions[0] {
		delete(positions, 0)
		c.titles++
	}
	if edited[0] {
		delete(edited, 0)
		c.retitled++
	}
	c.paragraphs += len(positions)
	c.edited += len(edited)
	fmt.Fprintf(w.out, "%s corrections requests=%d retries=%s timed=%d/%d\n",
		id, requests, retryCount(retries, len(times), requests), len(times), requests)
	if len(revisions) > 1 {
		for i, r := range revisions {
			r.show(w, id, i+1, i == len(revisions)-1)
		}
	}
	slices.SortFunc(times, time.Time.Compare)
	for len(times) > 0 {
		n := 1
		for n < len(times) && times[n].Equal(times[0]) {
			n++
		}
		fmt.Fprintf(w.out, "%s correction_time=%s requests=%d\n", id, times[0].UTC().Format(time.RFC3339Nano), n)
		times = times[n:]
	}
}

// show separates title outcomes from the paragraph counts for a repaired entry.
func (r correctionRevision) show(w *workflow, id string, revision int, current bool) {
	scope := "superseded"
	if current {
		scope = "current"
	}
	requested, edited := len(r.History.Positions), len(r.Edited)
	_, title := r.History.Positions[0]
	retitled := slices.Contains(r.Edited, 0)
	if title {
		requested--
	}
	if retitled {
		edited--
	}
	fmt.Fprintf(w.out, "%s %s corrections revision=%d requests=%d positions=%d edited=%d title_requested=%t title_edited=%t\n",
		id, scope, revision, r.History.Requests, requested, edited, title, retitled)
}

// retryCount avoids assigning zero retries to older receipts without request identities.
func retryCount(retries, timed, requests int) string {
	if timed != requests {
		return "unavailable"
	}
	return strconv.Itoa(retries)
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
		measured := totals.entries
		stamps, err := w.entryStats(id, stages, &totals)
		if err != nil {
			return fmt.Errorf("read stage times for %s: %w", id, err)
		}
		if measured == totals.entries {
			fmt.Fprintln(w.out, id, "corrections unavailable")
		}
		fmt.Fprintf(w.out, "%s", id)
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
	retries := "unavailable"
	if totals.entries > 0 {
		retries = retryCount(totals.retries, totals.timed, totals.requests)
		fmt.Fprintf(w.out, "correction_requests=%d requested_positions=%d edited_positions=%d requested_titles=%d edited_titles=%d",
			totals.requests, totals.paragraphs, totals.edited, totals.titles, totals.retitled)
	} else {
		fmt.Fprint(w.out, "correction_requests=unavailable requested_positions=unavailable edited_positions=unavailable")
	}
	fmt.Fprintf(w.out, " entries_with_history=%d/%d correction_retries=%s timed_requests=%d/%d\n",
		totals.entries, w.Limit, retries, totals.timed, totals.requests)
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
