package translation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// submit binds readiness to a complete draft and its frozen source.
func (w *workflow) submit() error {
	id := w.Entry
	if id == "" {
		return fmt.Errorf("submit requires --entry")
	}
	raw, err := w.stagedSource(id)
	if err != nil {
		return err
	}
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return fmt.Errorf("read submitted draft: %w", err)
	}
	src, err := parse(raw)
	if err != nil {
		return err
	}
	dst, err := parse(draft)
	if err != nil {
		return err
	}
	total, n := len(blocks.Split(src.body, -1)), len(blocks.Split(dst.body, -1))
	if w.Partial {
		if n > total {
			return fmt.Errorf("draft exceeds source block count")
		}
		if err := save(w.local(id, "chunk"), []byte(w.findingKey(id, draft, raw))); err != nil {
			return fmt.Errorf("share chunk: %w", err)
		}
		fmt.Fprintf(w.out, "Shared %s through block %d of %d\n", id, n, total)
		return w.pickup(id)
	}
	if total != n {
		return fmt.Errorf("submit requires all aligned blocks")
	}
	key := w.findingKey(id, draft, raw)
	if !w.matches(id, "first.submission", w.base(id)) {
		if err := save(w.local(id, "first.submission"), []byte(w.base(id))); err != nil {
			return fmt.Errorf("record first handoff: %w", err)
		}
	}
	if !w.matches(id, "submission", key) {
		if err := save(w.local(id, "submission"), []byte(key)); err != nil {
			return fmt.Errorf("submit draft: %w", err)
		}
	}
	fmt.Fprintln(w.out, "Submitted", id)
	return w.pickup(id)
}

// covered compares the actual validated body with the last explicitly inspected prefix.
func (w *workflow) covered(id string, pair validatedPair) bool {
	doc, err := parse(pair.target)
	if err != nil {
		return false
	}
	prior, err := w.readCheckpoint(id, pair.source, doc.Title)
	return err == nil && slices.Equal(prior, blocks.Split(doc.body, -1))
}

// requestEdits records one numbered list for a particular validated pair.
func (w *workflow) requestEdits(id string, pair validatedPair) error {
	if w.Request != pair.fingerprint || len(w.Findings) == 0 || w.Approve != "" || w.FullRead || w.approved(id, pair) {
		return fmt.Errorf("request requires the current unapproved fingerprint and findings")
	}
	doc, err := parse(pair.target)
	if err != nil {
		return err
	}
	return w.recordEdits(id, pair.source, doc.Title, blocks.Split(doc.body, -1))
}

// edit records the exact wording a reviewer wants to change, even across later appends.
type edit struct {
	Block   int    `json:"block"`
	Digest  string `json:"digest"`
	Finding string `json:"finding"`
}

// activeEdits carries forward only requests for the same source and unchanged blocks.
func (w *workflow) activeEdits(id string, source []byte, title string, lines []string) ([]edit, error) {
	data, err := os.ReadFile(w.local(id, "corrections"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read corrections: %w", err)
	}
	body, ok := strings.CutPrefix(string(data), w.base(id)+digest(source)+"\n")
	if !ok {
		return nil, nil
	}
	var edits []edit
	if err := json.Unmarshal([]byte(body), &edits); err != nil {
		return nil, fmt.Errorf("decode corrections: %w", err)
	}
	active := edits[:0]
	for _, e := range edits {
		if e.Block < 0 {
			return nil, fmt.Errorf("invalid correction block")
		}
		text := title
		if e.Block > 0 {
			if e.Block > len(lines) {
				continue
			}
			text = lines[e.Block-1]
		}
		if e.Digest == digest([]byte(text)) {
			active = append(active, e)
		}
	}
	return active, nil
}

// recordEdits merges a range's corrections into the outstanding list.
func (w *workflow) recordEdits(id string, source []byte, title string, lines []string) error {
	edits, err := w.activeEdits(id, source, title, lines)
	if err != nil {
		return err
	}
	for _, item := range w.Findings {
		index, text, ok := strings.Cut(item, "=")
		n, err := strconv.Atoi(index)
		if !ok || err != nil || n < 0 || n > len(lines) || strings.TrimSpace(text) == "" || strings.ContainsAny(item, "\r\n") {
			return fmt.Errorf("expected block=correction for blocks 0 to %d", len(lines))
		}
		original := title
		if n > 0 {
			original = lines[n-1]
		}
		e := edit{Block: n, Digest: digest([]byte(original)), Finding: item}
		if !slices.Contains(edits, e) {
			edits = append(edits, e)
		}
	}
	data, err := json.Marshal(edits)
	if err != nil {
		return fmt.Errorf("encode corrections: %w", err)
	}
	if err := save(w.local(id, "corrections"), append([]byte(w.base(id)+digest(source)+"\n"), data...)); err != nil {
		return fmt.Errorf("save corrections: %w", err)
	}
	fmt.Fprintln(w.out, "Requested corrections for", id)
	return nil
}

// corrections also works on an unvalidated partial draft.
func (w *workflow) corrections(id string, source, draft []byte) (string, bool, error) {
	doc, err := parse(draft)
	if err != nil {
		return "", false, err
	}
	edits, err := w.activeEdits(id, source, doc.Title, blocks.Split(doc.body, -1))
	if err != nil {
		return "", false, err
	}
	var list []string
	for _, e := range edits {
		list = append(list, e.Finding)
	}
	return strings.Join(list, "\n"), len(list) > 0, nil
}

// pickup lets a translator handle earlier feedback between writes without waiting.
func (w *workflow) pickup(throughID string) error {
	for _, id := range w.ids {
		if id > throughID {
			break
		}
		if id != throughID && w.pin(id, w.To) != "" {
			continue
		}
		if _, err := os.Stat(w.local(id, "corrections")); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return fmt.Errorf("locate corrections: %w", err)
		}
		source, err := w.stagedSource(id)
		if err != nil {
			return err
		}
		draft, err := os.ReadFile(w.local(id, w.To+".md"))
		if err != nil {
			return fmt.Errorf("read draft for feedback: %w", err)
		}
		if _, err := w.showCorrections(id, source, draft); err != nil {
			return err
		}
	}
	return nil
}

// showCorrections routes feedback even before the uploader has validated a draft.
func (w *workflow) showCorrections(id string, source, draft []byte) (bool, error) {
	edits, open, err := w.corrections(id, source, draft)
	if err != nil {
		return false, err
	}
	if open {
		fmt.Fprintf(w.out, "Corrections %s (%s)\n%s\n", id, w.local(id, w.To+".md"), edits)
	}
	return open, nil
}

// next saves coverage once before waiting. A timeout never advances another range.
func (w *workflow) next(ctx context.Context) error {
	if w.Wait < 0 || w.Limit < 1 || (w.Role != "translator" && w.Role != "uploader" && w.Role != "reviewer") {
		return fmt.Errorf("next requires a valid role, positive limit and nonnegative wait")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("wait for %s: %w", w.Role, err)
	}
	if len(w.Findings) > 0 && w.Checkpoint == "" {
		return fmt.Errorf("findings require an inspected checkpoint")
	}
	if w.Checkpoint != "" {
		if w.Role != "reviewer" || w.Entry == "" {
			return fmt.Errorf("checkpoint requires reviewer and --entry")
		}
		w.Start = 1
		if _, err := w.compareRange(w.Entry); err != nil {
			return err
		}
		w.Checkpoint = ""
		w.Findings = nil
	}
	if w.Wait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, w.Wait)
		defer cancel()
	}
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("wait for %s: %w", w.Role, err)
		}
		if current, err := os.ReadFile(filepath.Join(w.Book, "files.json")); err != nil || !bytes.Equal(current, w.original) {
			return fmt.Errorf("book pins changed, restart next")
		}
		ready, err := w.nextTask()
		if err != nil || ready {
			return err
		}
		if w.Wait == 0 {
			fmt.Fprintln(w.out, "No work")
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for %s: %w", w.Role, ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// nextTask preserves entry order while letting each role advance independently.
func (w *workflow) nextTask() (bool, error) {
	for i, id := range w.ids {
		if w.Entry != "" && w.Entry != id || w.Entry == "" && w.pin(id, w.To) != "" {
			continue
		}
		if _, err := os.Stat(w.local(id, "frozen")); os.IsNotExist(err) {
			return false, nil
		} else if err != nil {
			return false, fmt.Errorf("check staged source: %w", err)
		}
		raw, err := w.stagedSource(id)
		if err != nil {
			return false, err
		}
		pair := w.pair(id)
		if w.approved(id, pair) {
			continue
		}
		if pair.fingerprint != "" && w.Role == "uploader" {
			continue
		}
		draft, err := os.ReadFile(w.local(id, w.To+".md"))
		if err != nil && !os.IsNotExist(err) {
			return false, fmt.Errorf("read draft: %w", err)
		}
		key := w.findingKey(id, draft, raw)
		submitted := err == nil && w.matches(id, "submission", key)
		switch w.Role {
		case "translator":
			if len(draft) > 0 {
				if open, err := w.showCorrections(id, raw, draft); err != nil || open {
					return open, err
				}
			}
			if submitted || pair.fingerprint != "" {
				continue
			}
			return true, w.translatorInput(i, raw, draft)
		case "uploader":
			if !submitted {
				return false, nil
			}
			if err := w.validateSubmission(id, key); err != nil {
				return false, err
			}
			if w.Accept {
				fmt.Fprintln(w.out, "Validated", id)
			} else {
				fmt.Fprintln(w.out, "Resolve findings for", id)
			}
			return true, nil
		case "reviewer":
			if err != nil {
				return false, nil
			}
			return w.readerTask(id, raw, draft, pair)
		}
	}
	return false, nil
}

// readerTask returns unread prose or the validated fingerprint, never automatic approval.
func (w *workflow) readerTask(id string, raw, draft []byte, pair validatedPair) (bool, error) {
	w.Entry = id
	w.Start = 1
	_, err := os.Stat(w.local(id, "reader.checkpoint"))
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("locate checkpoint: %w", err)
	}
	w.Resume = err == nil
	if w.Resume {
		doc, err := parse(draft)
		if err != nil {
			return false, err
		}
		prior, err := w.readCheckpoint(id, raw, doc.Title)
		if err != nil {
			return false, err
		}
		if slices.Equal(prior, blocks.Split(doc.body, -1)) {
			if pair.fingerprint == "" {
				return false, nil
			}
			if _, open, err := w.corrections(id, pair.source, pair.target); err != nil || open {
				return false, err
			}
			fmt.Fprintln(w.out, "Entry:", id)
			return true, w.reviewPair()
		}
	}
	fmt.Fprintln(w.out, "Entry:", id)
	return w.compareRange(id)
}

// translatorInput combines the frozen original, matching glossary rows and continuity.
func (w *workflow) translatorInput(i int, raw, draft []byte) error {
	id := w.ids[i]
	fmt.Fprintf(w.out, "Entry: %s\nDraft: %s\n", id, w.local(id, w.To+".md"))
	notes, err := os.ReadFile(filepath.Join(w.Work, "notes.md"))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read notes: %w", err)
	}
	fmt.Fprintf(w.out, "Notes:\n%s\n", notes)
	terms, err := os.ReadFile(filepath.Join(w.Book, "glossary.md"))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read glossary: %w", err)
	}
	fmt.Fprintln(w.out, "Glossary:")
	for _, row := range strings.Split(string(terms), "\n") {
		cells := strings.Split(row, "|")
		if len(cells) < 4 || cells[0] != "" {
			continue
		}
		for _, term := range strings.Split(strings.TrimSpace(cells[1]), ", ") {
			if term != "" && bytes.Contains(raw, []byte(term)) {
				fmt.Fprintln(w.out, row)
				break
			}
		}
	}
	if err := w.endings(i); err != nil {
		return err
	}
	fmt.Fprintf(w.out, "Source:\n%s\n", raw)
	if len(draft) > 0 {
		fmt.Fprintf(w.out, "Existing draft, preserve before continuing:\n%s\n", draft)
	}
	return nil
}

// endings includes the previous entry and the preceding story after author notes.
func (w *workflow) endings(i int) error {
	for j := i - 1; j >= 0; j-- {
		id := w.ids[j]
		var raw, data []byte
		var err error
		if w.pin(id, w.To) != "" {
			raw, err = w.readPinned(id, w.From)
			if err == nil {
				data, err = w.readPinned(id, w.To)
			}
		} else {
			raw, err = w.stagedSource(id)
			if err == nil {
				data, err = os.ReadFile(w.local(id, w.To+".md"))
			}
			if err == nil && !w.matches(id, "submission", w.findingKey(id, data, raw)) && w.pair(id).target == nil {
				return fmt.Errorf("previous draft %s is incomplete", id)
			}
		}
		if err != nil {
			return fmt.Errorf("continuity for %s: %w", id, err)
		}
		src, err := parse(raw)
		if err != nil {
			return err
		}
		dst, err := parse(data)
		if err != nil {
			return err
		}
		story := src.Kind != "author-note" && (src.Kind != "" || !authorNote.MatchString(src.Title))
		if j == i-1 || story {
			lines := blocks.Split(dst.body, -1)
			fmt.Fprintf(w.out, "Ending %s: %s\n%s\n", id, dst.Title, strings.Join(lines[max(0, len(lines)-3):], "\n\n"))
		}
		if story {
			break
		}
	}
	return nil
}
