package translation

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// entryGroup selects an exact consecutive manifest range without skipping gaps.
func (w *workflow) entryGroup() ([]string, error) {
	first, found := slices.BinarySearch(w.ids, w.Entry)
	if !found || w.Limit < 1 {
		return nil, fmt.Errorf("specify --entry and a positive --limit")
	}
	if w.Limit > len(w.ids)-first {
		return nil, fmt.Errorf("only %d entries from %s, requested %d", len(w.ids)-first, w.Entry, w.Limit)
	}
	return w.ids[first : first+w.Limit], nil
}

// freezeSource records the exact reference and whether publication must update its pin.
func (w *workflow) freezeSource(id string, staged []byte, paired bool) error {
	_, prior := os.Lstat(w.local(id, ""))
	if err := save(w.local(id, "base"), []byte(w.base(id))); err != nil {
		return fmt.Errorf("record source: %w", err)
	}
	// Only a fresh handoff establishes zero requests. A retry or a source
	// repair must preserve prior findings, even when their history is missing.
	if os.IsNotExist(prior) {
		queue := correctionQueue{Edits: []edit{}, History: &correctionHistory{Positions: map[int]string{}}}
		data, err := w.encodeCorrections(id, staged, queue)
		if err != nil {
			return fmt.Errorf("initialize review history: %w", err)
		}
		if err := save(w.local(id, "corrections"), data); err != nil {
			return fmt.Errorf("save initial review history: %w", err)
		}
	}
	if paired {
		if err := save(w.local(id, "correction"), []byte(w.base(id)+digest(staged))); err != nil {
			return fmt.Errorf("stage correction: %w", err)
		}
	}
	if err := save(w.local(id, "source.md"), staged); err != nil {
		return fmt.Errorf("stage original: %w", err)
	}
	if err := save(w.local(id, "frozen"), []byte(w.sourceRecord(id, staged))); err != nil {
		return fmt.Errorf("freeze source: %w", err)
	}
	return nil
}

// stage checks the entire group before releasing new entry directories. A retry
// reuses identical handoffs without replacing any drafts or prior corrections.
func (w *workflow) stage(ctx context.Context) error {
	ids, err := w.entryGroup()
	if err != nil {
		return fmt.Errorf("select originals: %w", err)
	}
	if w.Input != "" {
		info, err := os.Stat(w.Input)
		if err != nil {
			return fmt.Errorf("check corrections directory %q: %w", w.Input, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("prepare --stage requires a directory for --input")
		}
	}
	if err := os.MkdirAll(w.Work, 0o755); err != nil {
		return fmt.Errorf("create workspace: %w", err)
	}
	tmp, err := os.MkdirTemp(w.Work, ".prepare-*")
	if err != nil {
		return fmt.Errorf("create staging area: %w", err)
	}
	defer os.RemoveAll(tmp)
	pending := *w
	pending.Work = tmp
	newIDs := make([]string, 0, len(ids))
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("prepare %s: %w", id, err)
		}
		data, err := w.groupSource(id)
		if err != nil {
			return fmt.Errorf("prepare %s: %w", id, err)
		}
		if data == nil {
			continue
		}
		if err := pending.freezeSource(id, data, digest(data) != w.pin(id, w.From)); err != nil {
			return fmt.Errorf("freeze %s: %w", id, err)
		}
		newIDs = append(newIDs, id)
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("verify staging pins: %w", err)
	}
	for _, id := range newIDs {
		if err := os.Rename(pending.local(id, ""), w.local(id, "")); err != nil {
			return fmt.Errorf("install prepared %s: %w", id, err)
		}
	}
	fmt.Fprintf(w.out, "Prepared: %d entries (%s through %s), %d new\n", len(ids), ids[0], ids[len(ids)-1], len(newIDs))
	return nil
}

// groupSource returns the reviewed bytes for a new handoff or nil for an exact retry.
func (w *workflow) groupSource(id string) ([]byte, error) {
	if w.pin(id, w.To) != "" {
		return nil, fmt.Errorf("already published, use single-entry preparation for revisions")
	}
	raw, err := w.readPinned(id, w.From)
	if err != nil {
		return nil, fmt.Errorf("read original: %w", err)
	}
	data, err := w.reviewedSource(id, raw)
	if err != nil {
		return nil, fmt.Errorf("reviewed source: %w", err)
	}
	doc, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse reviewed source: %w", err)
	}
	for _, issue := range w.sourceIssues(doc) {
		fmt.Fprintln(w.out, id, issue)
	}
	if _, err := os.Lstat(w.local(id, "")); os.IsNotExist(err) {
		return data, nil
	} else if err != nil {
		return nil, fmt.Errorf("check workspace: %w", err)
	}
	// Legacy entries without a frozen receipt can be read by stagedSource but
	// cannot establish the exact bytes for post-publication verification.
	if !w.matches(id, "base", w.base(id)) || !w.matches(id, "source.md", string(data)) ||
		!w.matches(id, "frozen", w.sourceRecord(id, data)) ||
		!bytes.Equal(data, raw) && !w.matches(id, "correction", w.base(id)+digest(data)) {
		return nil, fmt.Errorf("preserve existing workspace, check the source and use single-entry preparation for corrections")
	}
	return nil, nil
}

// reviewedSource selects an explicit repair before looking for a generated
// preview. Ambiguous promotions require editorial input to proceed.
func (w *workflow) reviewedSource(id string, raw []byte) ([]byte, error) {
	if w.Input != "" {
		candidate := *w
		candidate.Input = filepath.Join(w.Input, id, w.From+".md")
		if _, err := os.Lstat(candidate.Input); err == nil {
			old, err := parse(raw)
			if err != nil {
				return nil, fmt.Errorf("parse original: %w", err)
			}
			doc, err := candidate.correction(old)
			if err != nil {
				return nil, fmt.Errorf("check correction: %w", err)
			}
			return doc.markdown(), nil
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("check correction: %w", err)
		}
	}
	data, err := normalizeOriginal(raw)
	if err != nil {
		return nil, fmt.Errorf("check original: %w", err)
	}
	if !bytes.Equal(raw, data) {
		path := filepath.Join(w.Work, "originals", id, w.From+".md")
		if err := w.verifyPreview("normalize", path, originalChange{id, data}); err != nil {
			return nil, fmt.Errorf("verify normalization: %w", err)
		}
	}
	return data, nil
}

// readback verifies stored pairs against the local bilingual approvals.
func (w *workflow) readback(ctx context.Context) error {
	ids, err := w.entryGroup()
	if err != nil {
		return fmt.Errorf("select published entries: %w", err)
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("verify published %s: %w", id, err)
		}
		if err := w.verifyPublished(id); err != nil {
			return fmt.Errorf("verify published %s: %w", id, err)
		}
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("verify readback pins: %w", err)
	}
	fmt.Fprintf(w.out, "Verified: %d pairs (%s through %s)\n", len(ids), ids[0], ids[len(ids)-1])
	return nil
}

// verifyPublished checks current materialized pins against the exact pair approved
// under the previous pins. Publication intentionally leaves local receipts intact.
func (w *workflow) verifyPublished(id string) error {
	if w.pin(id, w.To) == "" {
		return fmt.Errorf("missing published %s pin", w.To)
	}
	source, err := w.readPinned(id, w.From)
	if err != nil {
		return fmt.Errorf("read original: %w", err)
	}
	target, err := w.readPinned(id, w.To)
	if err != nil {
		return fmt.Errorf("read translation: %w", err)
	}
	prior, err := w.localRevision(id)
	if err != nil {
		return fmt.Errorf("read prior pins: %w", err)
	}
	pair := prior.pair(id)
	if !prior.approved(id, pair) || !prior.matches(id, "frozen", prior.sourceRecord(id, pair.source)) {
		return fmt.Errorf("missing or stale staged source, validation or bilingual approval")
	}
	if !bytes.Equal(source, pair.source) || pair.correction == nil && prior.pin(id, w.From) != w.pin(id, w.From) {
		return fmt.Errorf("published original differs from approved source")
	}
	if !bytes.Equal(target, pair.target) {
		return fmt.Errorf("published translation differs from approved translation")
	}
	return nil
}

// localRevision reconstructs the pins under which this entry's receipts were recorded.
func (w *workflow) localRevision(id string) (*workflow, error) {
	base, err := os.ReadFile(w.local(id, "base"))
	if err != nil {
		return nil, fmt.Errorf("read base for %s: %w", id, err)
	}
	fields := strings.Split(string(base), "\n")
	if len(fields) != 7 || fields[3] == "" {
		return nil, fmt.Errorf("invalid prior pins")
	}
	prior := *w
	prior.pins = manifest{Integrity: map[string]string{
		id + "/" + w.From + ".md": fields[3],
		id + "/" + w.To + ".md":   fields[5],
	}}
	if prior.base(id) != string(base) {
		return nil, fmt.Errorf("prior pins belong to a different entry or edition")
	}
	return &prior, nil
}
