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

// publish stops at the first unreviewed gap unless a specific revision was selected.
func (w *workflow) publish(ctx context.Context) error {
	if !filepath.IsAbs(w.Writer) && !strings.HasPrefix(w.Writer, "./") {
		return fmt.Errorf("supply an explicit project writer path")
	}
	if w.Limit < 1 {
		return fmt.Errorf("limit must be positive")
	}
	if w.Entry == "" || w.pin(w.Entry, w.To) == "" {
		if err := w.requireBatch(); err != nil {
			return err
		}
	}
	count := 0
	for _, id := range w.ids {
		if count >= w.Limit {
			break
		}
		if w.Entry != "" && w.Entry != id || w.Entry == "" && w.pin(id, w.To) != "" {
			continue
		}
		pair := w.pair(id)
		if pair.target == nil {
			if count == 0 {
				return fmt.Errorf("%s needs validation and review", id)
			}
			break
		}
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

// requireBatch checks the whole group before the first call to the writer.
func (w *workflow) requireBatch() error {
	count := 0
	for _, id := range w.ids {
		if w.pin(id, w.To) != "" {
			continue
		}
		pair := w.pair(id)
		if pair.target == nil {
			if count == 0 || w.Entry != "" && id <= w.Entry {
				return fmt.Errorf("%s needs validation and review", id)
			}
			break
		}
		if n, stale := w.pending(id); n > 0 || stale {
			return fmt.Errorf("%s has pending findings or missing validation", id)
		}
		draft, err := os.ReadFile(w.local(id, w.To+".md"))
		if err != nil || !w.matches(id, "batch.pending", w.findingKey(id, draft, pair.source)) {
			return fmt.Errorf("%s needs current batch validation", id)
		}
		if !w.approved(id, pair) {
			return fmt.Errorf("%s needs independent bilingual review", id)
		}
		count++
	}
	if count == 0 {
		return nil
	}
	key, err := w.batchKey()
	if err != nil {
		return err
	}
	if !w.matches("", "batch.review", key) {
		return fmt.Errorf("run validate --batch on the current drafts and glossary before publishing")
	}
	return nil
}
