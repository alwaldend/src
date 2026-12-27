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

// correctionRecoveryKey binds a pending receipt to the old freeze, outstanding
// queue, intended replacement and exact bytes prepared before restaging.
func (w *workflow) correctionRecoveryKey(id string, staged, receipt []byte) (string, error) {
	previous, err := os.ReadFile(w.local(id, "corrections"))
	if err != nil {
		return "", fmt.Errorf("read prior corrections: %w", err)
	}
	frozen, err := os.ReadFile(w.local(id, "frozen"))
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("read prior freeze: %w", err)
	}
	key := w.correctionHeader(id, staged) + digest(frozen) + digest(previous) + digest(receipt)
	return digest([]byte(key)), nil
}

// recoverCorrections completes an interrupted replacement only when the
// saved evidence still matches. A stale receipt cannot restore a lost count.
func (w *workflow) recoverCorrections(id string, staged []byte) ([]byte, error) {
	pending, err := os.ReadFile(w.local(id, "corrections.pending"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read pending corrections: %w", err)
	}
	header, receipt, ok := bytes.Cut(pending, []byte("\n"))
	if !ok || !bytes.HasPrefix(receipt, []byte(w.correctionHeader(id, staged))) {
		return nil, nil
	}
	key, err := w.correctionRecoveryKey(id, staged, receipt)
	if err != nil || string(header) != key {
		return nil, nil
	}
	return receipt, nil
}

// stagedCorrections prepares an empty queue for a fresh or repaired source.
// A nil result leaves identical retries and missing histories alone.
func (w *workflow) stagedCorrections(id string, staged []byte, fresh bool) ([]byte, error) {
	queue := correctionQueue{Edits: []edit{}, History: &correctionHistory{Positions: map[int]string{}}}
	if !fresh {
		old, err := w.stagedSource(id)
		// A legacy handoff without a freeze can already expose the new
		// source while the old correction queue is still installed.
		if err != nil || bytes.Equal(old, staged) {
			receipt, err := w.recoverCorrections(id, staged)
			if err != nil {
				return nil, fmt.Errorf("recover interrupted source repair: %w", err)
			}
			return receipt, nil
		}
		queue.Previous = w.correctionRevisions(id, old, true)
		if queue.Previous == nil {
			// A restored source must not revive an older receipt left after
			// an interrupted restage. Keep its bytes as superseded evidence.
			data, err := os.ReadFile(w.local(id, "corrections"))
			if err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("check superseded corrections: %w", err)
			}
			if bytes.HasPrefix(data, []byte(w.correctionHeader(id, staged))) {
				return append([]byte("superseded\n"), data...), nil
			}
			return nil, nil
		}
	}
	data, err := w.encodeCorrections(id, staged, queue)
	if err != nil {
		return nil, fmt.Errorf("encode review history: %w", err)
	}
	if !fresh {
		key, err := w.correctionRecoveryKey(id, staged, data)
		if err != nil {
			return nil, fmt.Errorf("bind correction history: %w", err)
		}
		if err := save(w.local(id, "corrections.pending"), append([]byte(key+"\n"), data...)); err != nil {
			return nil, fmt.Errorf("stage correction history: %w", err)
		}
	}
	return data, nil
}

// freezeSource records the exact reference and whether publication must update its pin.
func (w *workflow) freezeSource(id string, staged []byte, paired bool) error {
	_, prior := os.Lstat(w.local(id, ""))
	var corrections []byte
	if os.IsNotExist(prior) || paired {
		data, err := w.stagedCorrections(id, staged, os.IsNotExist(prior))
		if err != nil {
			return fmt.Errorf("prepare review history: %w", err)
		}
		corrections = data
	}
	if err := save(w.local(id, "base"), []byte(w.base(id))); err != nil {
		return fmt.Errorf("record source: %w", err)
	}
	if paired {
		if err := save(w.local(id, "correction"), []byte(w.base(id)+digest(staged))); err != nil {
			return fmt.Errorf("stage correction: %w", err)
		}
	}
	if err := save(w.local(id, "source.md"), staged); err != nil {
		return fmt.Errorf("stage original: %w", err)
	}
	// Replace outstanding findings only after replacing their reference.
	if corrections != nil {
		if err := save(w.local(id, "corrections"), corrections); err != nil {
			return fmt.Errorf("save review history: %w", err)
		}
	}
	if err := save(w.local(id, "frozen"), []byte(w.sourceRecord(id, staged))); err != nil {
		return fmt.Errorf("freeze source: %w", err)
	}
	if paired {
		if err := os.Remove(w.local(id, "corrections.pending")); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("retire pending corrections: %w", err)
		}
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
