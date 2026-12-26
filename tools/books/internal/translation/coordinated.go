package translation

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// stageRepair retains the previous reference for comparison only. The existing
// checkpoint stays bound to its old source until the reviewer confirms a new display.
func (w *workflow) stageRepair(id string, staged, frozen []byte) error {
	// Receipts bound to earlier pins cannot authorize this revision. A retry
	// still needs the old review until freezeSource replaces the base.
	if !w.matches(id, "base", w.base(id)) {
		if w.LocalRepair {
			fmt.Fprintf(w.out, "No verified prior coverage for %s, reread from block 1\n", id)
		}
		return nil
	}
	prior, err := os.ReadFile(w.local(id, "source.md"))
	valid := err == nil && string(frozen) == w.sourceRecord(id, prior)
	same := valid && bytes.Equal(prior, staged)
	if same {
		if w.LocalRepair {
			return nil // An exact retry must not lose the original comparison.
		}
		if _, err := os.Stat(w.local(id, "reader.repair")); os.IsNotExist(err) {
			return nil // Ordinary retry with no change in review scope.
		} else if err != nil {
			return fmt.Errorf("check prior review scope: %w", err)
		}
	}
	draft, _ := os.ReadFile(w.local(id, w.To+".md"))
	dst, parseErr := parse(draft)
	if parseErr == nil && !same {
		edits, err := w.activeEdits(id, prior, dst.Title, blocks.Split(dst.body, -1))
		if err != nil {
			if w.LocalRepair {
				return fmt.Errorf("check outstanding corrections: %w", err)
			}
			fmt.Fprintln(w.out, "Could not verify prior corrections, check during the full reread:", err)
		}
		if len(edits) > 0 {
			if w.LocalRepair {
				return fmt.Errorf("resolve outstanding corrections for %s or prepare without --local-repair for a full reread", id)
			}
			fmt.Fprintf(w.out, "Revisit %d prior corrections for %s during the full reread\n", len(edits), id)
		}
	}
	confirmed := false
	if valid && parseErr == nil {
		_, err := w.readCheckpoint(id, prior, dst.Title)
		confirmed = err == nil
	}
	w.retainApprovalHistory(id)
	// A full reread cancels incremental coverage even for identical bytes.
	// Retire the repair marker last so an interrupted cancellation is retryable.
	retire := []string{"reader.displayed", "submission", "review", "bilingual.review"}
	if same || !confirmed {
		retire = append(retire, "reader.checkpoint")
	}
	for _, name := range append(retire, "reader.repair") {
		if err := os.Remove(w.local(id, name)); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("retire %s: %w", name, err)
		}
	}
	if !w.LocalRepair {
		return nil
	}
	if !confirmed {
		fmt.Fprintf(w.out, "No verified prior coverage for %s, reread from block 1\n", id)
		return nil
	}
	header := w.base(id) + digest(staged) + "\n"
	if err := save(w.local(id, "reader.repair"), append([]byte(header), prior...)); err != nil {
		return fmt.Errorf("save previous source: %w", err)
	}
	return nil
}

// repairPrefix verifies both sources and the confirmed translation again at
// display time. Missing or incompatible evidence always requests a full read.
func (w *workflow) repairPrefix(id string, raw []byte, src document, title string, draft []string) ([]string, []string) {
	record, err := os.ReadFile(w.local(id, "reader.repair"))
	prior, ok := bytes.CutPrefix(record, []byte(w.base(id)+digest(raw)+"\n"))
	if err != nil || !ok {
		return nil, nil
	}
	confirmed, err := w.readCheckpoint(id, prior, title)
	if err != nil || !alignedPrefix(confirmed, draft) {
		return nil, nil
	}
	old, err := parse(prior)
	if err != nil {
		return nil, nil
	}
	before, after := blocks.Split(old.body, -1), blocks.Split(src.body, -1)
	old.body, src.body = "", ""
	if old != src || len(before) != len(after) || !alignedPrefix(before, after) {
		return nil, nil
	}
	return confirmed, before
}

// alignedPrefix rejects removals and changed blocks found at a different
// position. An unread translation suffix may have been appended meanwhile.
func alignedPrefix(before, after []string) bool {
	if len(before) > len(after) {
		return false
	}
	old := make(map[string]bool, len(before))
	current := make(map[string]bool, len(after))
	for _, text := range before {
		old[text] = true
	}
	for _, text := range after {
		current[text] = true
	}
	for i, text := range before {
		if text != after[i] && (old[after[i]] || current[text]) {
			return false
		}
	}
	return true
}

// resolveDecision handles an explicit response before returning to ordered range selection.
func (w *workflow) resolveDecision() error {
	id := w.Entry
	if w.FullRead || w.Accept || w.Batch {
		return fmt.Errorf("review --next requires checkpoint coverage and an explicit decision")
	}
	if id != "" && w.pin(id, w.To) != "" {
		return fmt.Errorf("use manual review for published revisions")
	}
	if w.Approve == "" && w.Request == "" {
		if id != "" && w.Checkpoint == "" {
			return fmt.Errorf("--entry requires a checkpoint or decision with --next")
		}
		return nil
	}
	if id == "" || w.Checkpoint != "" || w.Approve != "" && w.Request != "" ||
		(w.Request != "") != (len(w.Findings) > 0) {
		return fmt.Errorf("specify --entry with either --approve or --request and findings")
	}
	for _, earlier := range w.ids {
		if earlier == id {
			break
		}
		if w.pin(earlier, w.To) == "" && !w.approved(earlier, w.pair(earlier)) {
			return fmt.Errorf("review %s before deciding %s", earlier, id)
		}
	}
	if w.approved(id, w.pair(id)) {
		return fmt.Errorf("%s is already approved", id)
	}
	raw, err := w.stagedSource(id)
	if err != nil {
		return fmt.Errorf("check source for %s: %w", id, err)
	}
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return fmt.Errorf("read submitted draft %s: %w", id, err)
	}
	if err := w.reviewSubmission(id, raw, draft); err != nil {
		return fmt.Errorf("decide %s: %w", id, err)
	}
	// A later draft may arrive during the same wait. Never reuse this decision.
	w.Entry, w.Request, w.Approve = "", "", ""
	w.Findings, w.Accept = nil, false
	return nil
}

// reviewSubmission binds the decision to both the validation receipt and every
// diagnostic. Recheck the same inputs on display, correction and approval.
func (w *workflow) reviewSubmission(id string, raw, draft []byte) error {
	if !w.matches(id, "submission", w.findingKey(id, draft, raw)) {
		return fmt.Errorf("stale submission for %s", id)
	}
	result, err := w.assess(raw, draft)
	if err != nil {
		return fmt.Errorf("validate %s: %w", id, err)
	}
	target := result.dst.markdown()
	pair := validatedPair{source: raw, target: target}
	if !w.covered(id, pair) {
		return fmt.Errorf("complete the current checkpoint for %s", id)
	}
	lines := blocks.Split(result.dst.body, -1)
	edits, err := w.activeEdits(id, raw, result.dst.Title, lines)
	if err != nil {
		return fmt.Errorf("check edits: %w", err)
	}
	if len(edits) > 0 {
		return fmt.Errorf("resolve requested corrections before deciding %s", id)
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("check submission: %w", err)
	}
	record := w.validationRecord(id, w.base(id), draft, target, raw)
	token := digest([]byte(record + "\n" + strings.Join(result.issues, "\n")))
	if w.Request == token {
		if err := w.recordEdits(id, raw, result.dst.Title, lines); err != nil {
			return fmt.Errorf("request edits: %w", err)
		}
		return nil
	}
	w.Accept = w.Approve == token
	if !w.Accept {
		fmt.Fprintln(w.out, "Entry:", id)
		showMetadata(w.out, w.From, result.src)
		showMetadata(w.out, w.To, result.dst)
		fmt.Fprintln(w.out, "Findings:", len(result.issues))
	}
	if err := w.report(id, "entry", draft, raw, result.issues); err != nil {
		return fmt.Errorf("record %s findings: %w", id, err)
	}
	if !w.Accept {
		for _, excerpt := range result.aligned {
			fmt.Fprintln(w.out, excerpt)
		}
		fmt.Fprintln(w.out, through(raw, result.dst.Title, lines))
		fmt.Fprintln(w.out, "Decision:", token)
		if w.Request != "" || w.Approve != "" {
			return fmt.Errorf("stale decision for %s, check the current findings and pair", id)
		}
		return nil
	}
	if err := w.saveValidation(id, target, record); err != nil {
		return fmt.Errorf("stage %s: %w", id, err)
	}
	w.Approve = digest([]byte(record))
	if err := w.reviewPair(); err != nil {
		return fmt.Errorf("approve %s: %w", id, err)
	}
	return nil
}

// showMetadata prints every publication field, including optional source provenance.
func showMetadata(out io.Writer, lang string, doc document) {
	fmt.Fprintf(out, "%s: title=%q author=%q kind=%q source=%q", lang, doc.Title, doc.Author, doc.Kind, doc.Source)
	if doc.OriginalSource != "" {
		fmt.Fprintf(out, " original_source=%q", doc.OriginalSource)
	}
	fmt.Fprintln(out)
}
