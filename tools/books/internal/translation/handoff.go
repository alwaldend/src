package translation

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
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
	if err := w.share(id, raw, draft, n, total, w.Partial); err != nil {
		return err
	}
	return w.pickup(id)
}

// share binds manual submissions and automatic range updates to the same receipts.
func (w *workflow) share(id string, raw, draft []byte, n, total int, partial bool) error {
	if partial {
		if n > total {
			return fmt.Errorf("draft exceeds source block count")
		}
		if err := save(w.local(id, "chunk"), []byte(w.findingKey(id, draft, raw))); err != nil {
			return fmt.Errorf("share chunk: %w", err)
		}
		fmt.Fprintf(w.out, "Shared %s through block %d of %d\n", id, n, total)
		return nil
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
	return nil
}

// covered compares the actual validated body with the last explicitly inspected prefix.
func (w *workflow) covered(id string, pair validatedPair) bool {
	doc, err := parse(pair.target)
	if err != nil {
		return false
	}
	prior, err := w.readCheckpoint(id, pair.source, doc)
	return err == nil && slices.Equal(prior, blocks.Split(doc.body, -1))
}

// requestEdits records one numbered list for a particular validated pair.
func (w *workflow) requestEdits(id string, pair validatedPair) error {
	if w.Request != pair.fingerprint || len(w.Findings) == 0 || w.Approve != "" || w.FullRead {
		return fmt.Errorf("request requires the current fingerprint and findings")
	}
	if w.approved(id, pair) != w.Reopen {
		return fmt.Errorf("use --reopen only for a currently approved fingerprint")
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

// correctionQueue saves current findings and their counts in a single replacement.
type correctionQueue struct {
	// Edits contains the outstanding findings at the last save.
	Edits []edit `json:"edits"`
	// History is absent when missing receipts prevent a full count.
	History *correctionHistory `json:"history,omitempty"`
	// Previous preserves measurements only. Retired findings cannot request changes.
	Previous []correctionRevision `json:"previous,omitempty"`
}

// correctionHeader binds findings and their measurements to one source and base.
func (w *workflow) correctionHeader(id string, source []byte) string {
	return w.base(id) + digest(source) + "\n"
}

// encodeCorrections binds the current findings and their counts to the same source.
func (w *workflow) encodeCorrections(id string, source []byte, queue correctionQueue) ([]byte, error) {
	data, err := json.Marshal(queue)
	if err != nil {
		return nil, fmt.Errorf("encode corrections for %s: %w", id, err)
	}
	return append([]byte(w.correctionHeader(id, source)), data...), nil
}

// activeEdits carries forward only requests for the same source and unchanged blocks.
func (w *workflow) activeEdits(id string, source []byte, title string, lines []string) ([]edit, error) {
	queue, err := w.readCorrections(id, source, title, lines)
	if err != nil {
		return nil, fmt.Errorf("load edits for %s: %w", id, err)
	}
	return queue.Edits, nil
}

// readCorrections retires outdated findings without erasing measured requests.
func (w *workflow) readCorrections(id string, source []byte, title string, lines []string) (correctionQueue, error) {
	data, err := os.ReadFile(w.local(id, "corrections"))
	if err != nil && !os.IsNotExist(err) {
		return correctionQueue{}, fmt.Errorf("read corrections: %w", err)
	}
	body, ok := strings.CutPrefix(string(data), w.correctionHeader(id, source))
	if !ok {
		// A later request cannot reconstruct missing or pre-repair history.
		return correctionQueue{}, nil
	}
	var queue correctionQueue
	if strings.HasPrefix(strings.TrimSpace(body), "[") {
		err = json.Unmarshal([]byte(body), &queue.Edits)
	} else {
		err = json.Unmarshal([]byte(body), &queue)
	}
	if err != nil {
		return correctionQueue{}, fmt.Errorf("decode corrections: %w", err)
	}
	if !queue.History.valid() || queue.History.Requests < len(queue.Edits) ||
		len(queue.Edits) == 0 && queue.History.Requests > 0 {
		queue.History = nil
	}
	if queue.Edits == nil || len(queue.Edits) == 0 && queue.History == nil {
		return correctionQueue{}, fmt.Errorf("empty corrections receipt")
	}
	// Older counters have no timestamps. Their last saved messages still
	// identify retries, including when a translator has since edited the text.
	if h := queue.History; h != nil && h.Findings == nil {
		h.Findings = make(map[string]time.Time, len(queue.Edits))
		for _, e := range queue.Edits {
			h.Findings[digest([]byte(e.Finding))] = time.Time{}
		}
	}
	active := queue.Edits[:0]
	for _, e := range queue.Edits {
		if e.Block < 0 {
			return correctionQueue{}, fmt.Errorf("invalid correction block")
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
	queue.Edits = active
	return queue, nil
}

// mergeFindings validates numbered messages against the exact displayed wording.
func mergeFindings(edits []edit, findings []string, title string, lines []string) ([]edit, error) {
	for _, item := range findings {
		index, text, ok := strings.Cut(item, "=")
		n, err := strconv.Atoi(index)
		if !ok || err != nil || n < 0 || n > len(lines) || strings.TrimSpace(text) == "" || strings.ContainsAny(item, "\r\n") {
			return nil, fmt.Errorf("expected block=correction for blocks 0 to %d", len(lines))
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
	return edits, nil
}

// recordEdits merges a range's corrections into the outstanding list.
func (w *workflow) recordEdits(id string, source []byte, title string, lines []string) error {
	queue, err := w.readCorrections(id, source, title, lines)
	if err != nil {
		return fmt.Errorf("load corrections for %s: %w", id, err)
	}
	prior := len(queue.Edits)
	queue.Edits, err = mergeFindings(queue.Edits, w.Findings, title, lines)
	if err != nil {
		return fmt.Errorf("check edits: %w", err)
	}
	if queue.History != nil {
		queue.History.add(queue.Edits[prior:], len(w.Findings))
	}
	data, err := w.encodeCorrections(id, source, queue)
	if err != nil {
		return fmt.Errorf("prepare edits for %s: %w", id, err)
	}
	// Validate the full request before withdrawing approval. A failed write
	// after withdrawal must still leave the pair blocked from publication.
	if w.Reopen {
		if err := w.checkPins(); err != nil {
			return fmt.Errorf("check pins before reopening %s: %w", id, err)
		}
		if w.pair(id).fingerprint != w.Request || !w.matches(id, "bilingual.review", w.Request) {
			return fmt.Errorf("stale fingerprint for %s", id)
		}
		w.recordFirstApproval(id, true)
		if err := os.Remove(w.local(id, "bilingual.review")); err != nil {
			return fmt.Errorf("withdraw approval for %s: %w", id, err)
		}
	}
	if err := save(w.local(id, "corrections"), data); err != nil {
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
	if len(edits) == 0 {
		return "", false, nil
	}
	src, err := parse(source)
	if err != nil {
		return "", false, fmt.Errorf("read correction context: %w", err)
	}
	a, b := blocks.Split(src.body, -1), blocks.Split(doc.body, -1)
	var list []string
	for _, e := range edits {
		if e.Block > len(a) {
			return "", false, fmt.Errorf("correction exceeds source block count")
		}
		from, to := src.Title, doc.Title
		if e.Block > 0 {
			from, to = a[e.Block-1], b[e.Block-1]
		}
		list = append(list, fmt.Sprintf("%s\n    %s: %s\n    %s: %s\nFix: %s", e.Finding, w.From, from, w.To, to, w.fixToken(id, source, e)))
	}
	return strings.Join(list, "\n"), true, nil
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
		if os.IsNotExist(err) {
			// A staged but undrafted entry can already have an empty history.
			queue, readErr := w.readCorrections(id, source, "", nil)
			// A superseded receipt has no queue for the current source.
			if readErr == nil && (queue.Edits == nil || queue.History != nil && queue.History.Requests == 0) {
				continue
			}
		}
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

// next resumes ordered selection after a checkpoint unless revising a published entry.
func (w *workflow) next(ctx context.Context) error {
	if w.Wait < 0 || w.Limit < 1 || (w.Role != "translator" && w.Role != "uploader" && w.Role != "reviewer") {
		return fmt.Errorf("next requires a valid role, positive limit and nonnegative wait")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("wait for %s: %w", w.Role, err)
	}
	if w.Next {
		if err := w.resolveDecision(); err != nil {
			return fmt.Errorf("review handoff: %w", err)
		}
	}
	if len(w.Findings) > 0 && w.Checkpoint == "" {
		return fmt.Errorf("findings require an inspected checkpoint")
	}
	if w.Checkpoint != "" {
		if w.Role != "reviewer" || w.Entry == "" {
			return fmt.Errorf("checkpoint requires reviewer and --entry")
		}
		w.Start = 1
		saved, err := w.compareRange(w.Entry)
		if err != nil {
			return fmt.Errorf("checkpoint %s: %w", w.Entry, err)
		}
		if !saved {
			return fmt.Errorf("cannot checkpoint %s without a draft", w.Entry)
		}
		if w.pin(w.Entry, w.To) == "" {
			w.Entry = ""
		}
		w.Checkpoint = ""
		w.Findings = nil
	}
	return w.waitForTask(ctx, w.ThroughEntry != "", w.nextTask)
}

// waitForTask observes one book snapshot until work arrives or the bounded wait ends.
// A batch worker can report an idle poll, but caller cancellation always wins.
func (w *workflow) waitForTask(ctx context.Context, batch bool, task func() (bool, error)) error {
	caller := ctx
	if w.Wait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, w.Wait)
		defer cancel()
	}
	for {
		if err := ctx.Err(); err != nil {
			if batch && err == context.DeadlineExceeded && caller.Err() == nil {
				if err := w.checkPins(); err != nil {
					return fmt.Errorf("check pins after waiting: %w", err)
				}
				fmt.Fprintln(w.out, "No work")
				return nil
			}
			return fmt.Errorf("wait for %s: %w", w.Role, err)
		}
		if err := w.checkPins(); err != nil {
			return err
		}
		ready, err := task()
		if err != nil || ready {
			return err
		}
		if w.Wait == 0 {
			fmt.Fprintln(w.out, "No work")
			return nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

// nextTask preserves entry order while letting each role advance independently.
func (w *workflow) nextTask() (bool, error) {
	feedback := false
	readAhead := false
	sampled := w.ThroughEntry != ""
	for i, id := range w.ids {
		if w.Entry != "" && w.Entry != id || w.Entry == "" && w.pin(id, w.To) != "" {
			continue
		}
		if _, err := os.Stat(w.local(id, "frozen")); os.IsNotExist(err) {
			return feedback, nil
		} else if err != nil {
			return false, fmt.Errorf("check staged source: %w", err)
		}
		raw, err := w.stagedSource(id)
		if err != nil {
			return false, err
		}
		pair := w.pair(id)
		if w.approved(id, pair) {
			if w.Role == "reviewer" || sampled {
				key, flag, err := w.currentSample(id, pair)
				if err != nil {
					return false, fmt.Errorf("check blind findings for %s: %w", id, err)
				}
				if flag.pending() && w.Role == "reviewer" {
					return true, w.showObjection(id, pair, flag)
				}
				sampled = sampled && !flag.pending() && w.matches(id, "sample.checked", key)
			}
			continue
		}
		sampled = false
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
				open, err := w.showCorrections(id, raw, draft)
				if err != nil {
					return false, err
				}
				feedback = feedback || open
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
			if err == nil {
				canDecide := pair.fingerprint != ""
				if w.Next {
					canDecide = submitted
				}
				ready, err := w.readerTask(id, raw, draft, !readAhead && canDecide)
				if err != nil {
					return false, fmt.Errorf("review %s: %w", id, err)
				}
				if ready {
					return true, nil
				}
			}
			readAhead = true
		}
	}
	if sampled {
		return w.finishBatch()
	}
	return feedback, nil
}

// readerTask offers unread prose in any entry but only the first pending decision.
func (w *workflow) readerTask(id string, raw, draft []byte, canDecide bool) (bool, error) {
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
		prior, err := w.readCheckpoint(id, raw, doc)
		if w.Next && err == errStaleCheckpoint {
			// Compare against verified repair evidence or restart from block one.
			fmt.Fprintln(w.out, "Entry:", id)
			return w.compareRange(id)
		}
		if err != nil {
			return false, err
		}
		if slices.Equal(prior, blocks.Split(doc.body, -1)) {
			if !canDecide {
				return false, nil
			}
			if _, open, err := w.corrections(id, raw, draft); err != nil || open {
				return false, err
			}
			if w.Next {
				return true, w.reviewSubmission(id, raw, draft)
			}
			// A new glossary check can reopen findings on the same validated text.
			if w.Entry == "" {
				if n, stale := w.pending(id); n != 0 || stale {
					return false, nil
				}
			}
			fmt.Fprintln(w.out, "Entry:", id)
			w.Entry = id
			return true, w.reviewPair()
		}
	}
	fmt.Fprintln(w.out, "Entry:", id)
	return w.compareRange(id)
}

// DefaultRange is the number of new paragraphs in a standard reader handoff.
const DefaultRange = 125

// translatorInput shows only the next source range and enough context to resume it.
func (w *workflow) translatorInput(i int, raw, draft []byte) error {
	id := w.ids[i]
	src, err := parse(raw)
	if err != nil {
		return fmt.Errorf("read source range: %w", err)
	}
	lines := blocks.Split(src.body, -1)
	var dst document
	var done []string
	if len(draft) > 0 {
		dst, err = parse(draft)
		if err != nil {
			return fmt.Errorf("resume draft: %w", err)
		}
		done = blocks.Split(dst.body, -1)
		if len(done) > len(lines) {
			return fmt.Errorf("draft exceeds source block count")
		}
	}
	start := len(done)
	at := w.position(id, start+1, raw, draft)
	if w.fixOnly {
		// The receipt identifies the range already shown, even before its first append.
		receipt, err := os.ReadFile(w.local(id, "drafting.start"))
		if err == nil && strings.HasPrefix(string(receipt), at+"\n") {
			fmt.Fprintf(w.out, "Range unchanged. Run next to redisplay.\nAdvance: %s\n", at)
			return nil
		}
	}
	fmt.Fprintf(w.out, "Entry: %s\nDraft: %s\n", id, w.local(id, w.To+".md"))
	glossary, provisional, err := w.handoffTerms(id)
	if err != nil {
		return fmt.Errorf("terms for %s: %w", id, err)
	}
	if start == 0 || w.At == "" {
		if err := w.showContinuity(id, raw, glossary); err != nil {
			return fmt.Errorf("continuity for %s: %w", id, err)
		}
	}
	if start == len(lines) {
		fmt.Fprintf(w.out, "Complete draft awaiting manual submit --entry %s\n", id)
		return nil
	}
	if start == 0 {
		if err := w.endings(i); err != nil {
			return fmt.Errorf("previous ending for %s: %w", id, err)
		}
	} else if w.At == "" {
		fmt.Fprintf(w.out, "Draft ending: %s\n%s\n", dst.Title, strings.Join(done[max(0, start-3):], "\n\n"))
	}
	end := start + min(w.Limit, len(lines)-start)
	text := src.Title + "\n" + strings.Join(lines[start:end], "\n")
	matches := w.showTerms("Glossary", glossary, text)
	if provisional != "" {
		matches = append(matches, w.showTerms("Provisional", provisional, text)...)
		glossary += "\n" + provisional
	}
	if language, _, _ := strings.Cut(w.From, "-"); strings.EqualFold(language, "zh") {
		w.showHistory(i, maskKnownTerms(text, matches), glossary, at)
	}
	fmt.Fprintln(w.out, "Source:", src.Title)
	if src.Author != "" {
		fmt.Fprintln(w.out, "Author:", src.Author)
	}
	if src.Kind != "" {
		fmt.Fprintln(w.out, "Kind:", src.Kind)
	}
	for j := start; j < end; j++ {
		fmt.Fprintf(w.out, "[%d] %s\n", j+1, lines[j])
	}
	fmt.Fprintf(w.out, "Blocks %d–%d of %d\nAdvance: %s\n", start+1, end, len(lines), at)
	w.startDrafting(id, at)
	return nil
}

// showContinuity combines book-wide voice, current relationships and source-specific advice.
func (w *workflow) showContinuity(id string, raw []byte, glossary string) error {
	w.showContext("Voice", glossaryVoice(glossary))
	if err := w.showContextFile("Arc", filepath.Join(w.Work, "arc.md"), ""); err != nil {
		return fmt.Errorf("read arc: %w", err)
	}
	if err := w.showNotes(); err != nil {
		return fmt.Errorf("recent notes: %w", err)
	}
	if err := w.showContextFile("Brief", w.local(id, "brief.md"), w.sourceRecord(id, raw)+"\n\n"); err != nil {
		return fmt.Errorf("read brief: %w", err)
	}
	return nil
}

// maxContextRunes limits each advisory excerpt, including wrapped paragraphs.
const maxContextRunes = 1024

// showContextFile reads an optional excerpt, checking any required source receipt first.
func (w *workflow) showContextFile(label, path, receipt string) error {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %q: %w", path, err)
	}
	defer file.Close()
	limit := int64(len(receipt) + maxContextRunes*utf8.UTFMax + 1)
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}
	body, ok := strings.CutPrefix(string(data), receipt)
	if !ok {
		fmt.Fprintln(w.out, "Skipped brief. Check it against the current frozen source.")
		return nil
	}
	w.showContext(label, body)
	return nil
}

// showContext bounds each advisory excerpt without cutting a UTF-8 character.
func (w *workflow) showContext(label, text string) {
	excerpt := fmt.Sprintf("%.*s", maxContextRunes, text)
	if strings.TrimSpace(excerpt) == "" {
		return
	}
	if len(excerpt) < len(text) && strings.TrimSpace(text[len(excerpt):]) != "" {
		excerpt += "…"
	}
	fmt.Fprintf(w.out, "%s: %s\n", label, strings.TrimSpace(excerpt))
}

// glossaryVoice reads the first prose paragraph before the terminology tables.
func glossaryVoice(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if header, ok := strings.CutPrefix(text, "---\n"); ok {
		_, text, _ = strings.Cut(header, "\n---\n")
	}
	text, _, _ = strings.Cut(text, "\n|")
	for _, block := range blocks.Split(text, -1) {
		p := strings.TrimSpace(block)
		if p != "" && !strings.HasPrefix(p, "#") && !strings.HasPrefix(p, "|") {
			return p
		}
	}
	return ""
}

// showNotes keeps open questions visible even when their chapter summary has scrolled out.
func (w *workflow) showNotes() error {
	path := filepath.Join(w.Work, "notes.md")
	notes, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read notes: %w", err)
	}
	lines := strings.FieldsFunc(string(notes), func(r rune) bool { return r == '\n' || r == '\r' })
	if len(lines) > 0 {
		fmt.Fprintln(w.out, "Notes:", path)
		for i, line := range lines {
			if i >= len(lines)-3 || strings.HasPrefix(strings.TrimSpace(line), "- [ ] ") {
				fmt.Fprintln(w.out, line)
			}
		}
	}
	return nil
}

// usageAlias extracts Chinese names and phrases in usage notes, ignoring isolated characters.
var usageAlias = regexp.MustCompile(`\p{Han}{2,}`)

// handoffTerms scopes advisory rows to the current unpublished run. They
// never participate in validation, publication keys or blind review.
func (w *workflow) handoffTerms(id string) (string, string, error) {
	glossary, _, err := readGlossary(filepath.Join(w.Book, "glossary.md"))
	if err != nil {
		return "", "", fmt.Errorf("book terms: %w", err)
	}
	if w.pin(id, w.To) == "" {
		for _, first := range w.ids {
			if w.pin(first, w.To) == "" {
				local, _, err := readGlossary(filepath.Join(w.Work, "provisional", first+".md"))
				if err != nil {
					return "", "", fmt.Errorf("provisional terms: %w", err)
				}
				return glossary, local, nil
			}
		}
	}
	return glossary, "", nil
}

// showTerms displays matching rows and returns their source forms and
// usage aliases. Both tables see the same unmasked text.
func (w *workflow) showTerms(label, glossary, text string) []string {
	shown := false
	language, _, _ := strings.Cut(w.From, "-")
	chinese := strings.EqualFold(language, "zh")
	var matches []string
	for _, row := range strings.Split(glossary, "\n") {
		cells := strings.Split(row, "|")
		if len(cells) < 4 || cells[0] != "" {
			continue
		}
		terms := strings.Split(strings.TrimSpace(cells[1]), ", ")
		if chinese {
			terms = append(terms, usageAlias.FindAllString(cells[3], -1)...)
		}
		matched := false
		for _, term := range terms {
			if term != "" && strings.Contains(text, term) {
				matched = true
				matches = append(matches, term)
			}
		}
		if matched {
			if !shown {
				fmt.Fprintln(w.out, label+":")
				shown = true
			}
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			fmt.Fprintln(w.out, strings.Join(cells, "|"))
		}
	}
	return matches
}

// maskKnownTerms hides longer matches first so a nickname cannot leave
// part of a full name in the historical search.
func maskKnownTerms(text string, matches []string) string {
	slices.SortFunc(matches, func(a, b string) int { return len(b) - len(a) })
	mask := make([]string, 0, 2*len(matches))
	for _, term := range matches {
		mask = append(mask, term, " ")
	}
	return strings.NewReplacer(mask...).Replace(text)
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
		story := !src.isAuthorNote()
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
