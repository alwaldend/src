package translation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// receipt accepts only the project writer's path and integrity fields.
var receipt = regexp.MustCompile(`^\s*path\s*=\s*"([^"]+)",\s*integrity\s*=\s*"([^"]+)",\s*$`)

// upload stages a verified pin in memory. Only recordPins changes the manifest.
func (w *workflow) upload(ctx context.Context, id, lang, input, expected string) error {
	if !filepath.IsAbs(w.Writer) && !strings.HasPrefix(w.Writer, "./") {
		return fmt.Errorf("supply an explicit project writer path")
	}
	path, err := filepath.Abs(input)
	if err != nil {
		return fmt.Errorf("resolve reviewed path: %w", err)
	}
	key := id + "/" + lang + ".md"
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, w.Writer, path, "--path", filepath.Base(w.Book)+"/"+key)
	result, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("writer for %s: %w", key, err)
	}
	fields := receipt.FindSubmatch(result)
	if fields == nil || string(fields[1]) != w.Book+"/"+key || string(fields[2]) != expected {
		return fmt.Errorf("incorrect writer receipt for %s", key)
	}
	w.pins.Integrity[key] = expected
	fmt.Fprintln(w.out, "Verified receipt", key, expected)
	return nil
}

// recordPins publishes a complete entry in one manifest replacement.
func (w *workflow) recordPins(id string) error {
	data, err := json.MarshalIndent(w.pins, "", "    ")
	if err != nil {
		return fmt.Errorf("encode book pins: %w", err)
	}
	data = append(data, '\n')
	manifestPath := filepath.Join(w.Book, "files.json")
	current, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("reread pins: %w", err)
	}
	if !bytes.Equal(current, w.original) {
		return fmt.Errorf("manifest changed during publication of %s, reconcile writer receipts", id)
	}
	if err := save(manifestPath, data); err != nil {
		return fmt.Errorf("record verified pins for %s: %w", id, err)
	}
	w.original = data
	return nil
}

// publish checks the full request before sending any files to the writer.
func (w *workflow) publish(ctx context.Context) error {
	if !filepath.IsAbs(w.Writer) && !strings.HasPrefix(w.Writer, "./") {
		return fmt.Errorf("supply an explicit project writer path")
	}
	ids, err := w.releaseEntries()
	if err != nil {
		return fmt.Errorf("select publication range: %w", err)
	}
	if err := w.preflightRelease(ids); err != nil {
		return fmt.Errorf("check publication range: %w", err)
	}
	count := 0
	for _, id := range ids {
		pair := w.pair(id)
		if pending, stale := w.pending(id); pending > 0 || stale {
			return fmt.Errorf("%s has pending findings or missing validation", id)
		}
		if !w.approved(id, pair) {
			return fmt.Errorf("%s needs independent bilingual review", id)
		}
		correction := pair.correction
		expected := digest(pair.target)
		if expected == w.pin(id, w.To) && correction == nil {
			continue
		}
		if correction != nil {
			if err := w.upload(ctx, id, w.From, w.local(id, "source.md"), digest(correction)); err != nil {
				return fmt.Errorf("correct original %s: %w", id, err)
			}
		}
		if expected != w.pin(id, w.To) {
			if err := w.upload(ctx, id, w.To, w.local(id, "ready.md"), expected); err != nil {
				return fmt.Errorf("entry %s: %w", id, err)
			}
		}
		if err := w.recordPins(id); err != nil {
			return fmt.Errorf("publish pair %s: %w", id, err)
		}
		fmt.Fprintln(w.out, "Published", id)
		count++
	}
	fmt.Fprintf(w.out, "Uploaded: %d\n", count)
	return nil
}

// releaseEntries fixes the end of the range before skipping a retry's verified
// prefix. A new revision based on current pins is always a single-entry request.
func (w *workflow) releaseEntries() ([]string, error) {
	ids, err := w.entryGroup()
	if err != nil {
		return nil, fmt.Errorf("select entries: %w", err)
	}
	for len(ids) > 0 && w.pin(ids[0], w.To) != "" {
		id := ids[0]
		if w.Limit == 1 && w.matches(id, "base", w.base(id)) {
			return ids, nil
		}
		if err := w.checkPublishedEntry(id, w.RequireSamples); err != nil {
			return nil, fmt.Errorf("verify published prefix: %w", err)
		}
		ids = ids[1:]
	}
	if len(ids) > 0 {
		for _, id := range w.ids {
			if id == ids[0] {
				break
			}
			if w.pin(id, w.To) == "" {
				return nil, fmt.Errorf("publish earlier entry %s first", id)
			}
		}
	}
	return ids, nil
}

// checkPublishedEntry verifies saved approvals using the original pins on a retry.
func (w *workflow) checkPublishedEntry(id string, requireSamples bool) error {
	prior, err := w.localRevision(id)
	if err != nil {
		return fmt.Errorf("check published %s: %w", id, err)
	}
	if w.Limit > 1 && prior.pin(id, w.To) != "" {
		return fmt.Errorf("publish revision %s separately with --limit 1", id)
	}
	pair := prior.pair(id)
	if !prior.approved(id, pair) || digest(pair.source) != w.pin(id, w.From) || digest(pair.target) != w.pin(id, w.To) {
		return fmt.Errorf("published %s differs from the approved local pair", id)
	}
	prior.RequireSamples = requireSamples
	if err := prior.checkSampleRelease(id); err != nil {
		return fmt.Errorf("check published %s: %w", id, err)
	}
	return nil
}

// batchKey models the pins after publication. A successful partial upload
// replaces a ready digest with the identical pin, allowing a safe restart.
func (w *workflow) batchKey() (string, error) {
	glossary, err := os.ReadFile(filepath.Join(w.Book, "glossary.md"))
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("read batch glossary: %w", err)
	}
	var b strings.Builder
	fmt.Fprintln(&b, w.Book, w.From, w.To, digest(glossary))
	gap := false
	for _, id := range w.ids {
		source, target := w.pin(id, w.From), w.pin(id, w.To)
		if target == "" && !gap {
			if pair := w.pair(id); pair.target != nil {
				target = digest(pair.target)
				if pair.correction != nil {
					source = digest(pair.correction)
				}
			} else {
				gap = true
			}
		}
		fmt.Fprintln(&b, id, source, target)
	}
	return digest([]byte(b.String())), nil
}

// preflightRelease requires a current batch check for every new translation.
// Only an explicit single revision can use its own review without that check.
func (w *workflow) preflightRelease(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	revision := len(ids) == 1 && w.pin(ids[0], w.To) != ""
	for _, id := range ids {
		if !revision && w.pin(id, w.To) != "" {
			return fmt.Errorf("published entry %s follows an unpublished entry in this range", id)
		}
		pair := w.pair(id)
		if pair.target == nil {
			return fmt.Errorf("%s needs validation and review", id)
		}
		if n, stale := w.pending(id); n > 0 || stale {
			return fmt.Errorf("%s has pending findings or missing validation", id)
		}
		if _, err := w.currentAssessment(id, pair); err != nil {
			return err
		}
		if !revision {
			draft, err := os.ReadFile(w.local(id, w.To+".md"))
			if err != nil {
				return fmt.Errorf("read batch draft %s: %w", id, err)
			}
			if !w.matches(id, "batch.pending", w.findingKey(id, draft, pair.source)) {
				return fmt.Errorf("%s needs current batch validation", id)
			}
		}
		if err := w.checkSampleRelease(id); err != nil {
			return fmt.Errorf("verify approval for %s: %w", id, err)
		}
	}
	if revision {
		return nil
	}
	key, err := w.batchKey()
	if err != nil {
		return fmt.Errorf("compute batch key: %w", err)
	}
	if !w.matches("", "batch.review", key) {
		return fmt.Errorf("run validate --batch on the current drafts and glossary before publishing")
	}
	return nil
}
