package translation

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// position prevents duplicate appends or continuation from a superseded local range.
func (w *workflow) position(id string, start int, source, draft []byte) string {
	return fmt.Sprintf("%s:%d:%s", id, start, digest([]byte(w.findingKey(id, draft, source))))
}

// fixToken identifies the requested wording without expiring when other blocks change.
func (w *workflow) fixToken(id string, source []byte, e edit) string {
	key := w.base(id) + digest(source) + "\n" + e.Digest
	return fmt.Sprintf("%s:%d:%s", id, e.Block, strings.TrimSuffix(digest([]byte(key)), "="))
}

// update holds a checked, per-entry replacement until all requested edits are valid.
type update struct {
	// id identifies the staged entry.
	id string
	// raw is its frozen source Markdown.
	raw []byte
	// before is the precise draft the translator used, or nil for a new entry.
	before []byte
	// after includes the authorized replacements and any new range.
	after []byte
	// count is the resulting translation block count.
	count int
	// total is the source block count for automatic submission.
	total int
	// chunk describes only newly appended blocks, excluding corrections.
	chunk draftChunk
}

// advance performs one sequential translator turn. Only the translator writes drafts.
func (w *workflow) advance(ctx context.Context) error {
	if w.Limit < 1 || w.At == "" && len(w.Fixes) == 0 {
		return fmt.Errorf("advance requires --at or --fix and a positive limit")
	}
	id, _, _ := strings.Cut(w.At, ":")
	changes := make(map[string]map[string]string)
	if w.At != "" {
		if id == "" || w.Chunk == nil {
			return fmt.Errorf("expected an Advance token and Markdown input")
		}
		changes[id] = nil
	}
	for _, fix := range w.Fixes {
		target, value, ok := strings.Cut(fix, "=")
		key, _, found := strings.Cut(target, ":")
		if !ok || !found || !utf8.ValidString(value) || strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("expected --fix TOKEN=single-line replacement")
		}
		if changes[key] == nil {
			changes[key] = map[string]string{}
		}
		if _, dup := changes[key][target]; dup {
			return fmt.Errorf("duplicate correction %s", target)
		}
		changes[key][target] = value
	}
	var chunk string
	var received time.Time
	if w.At != "" {
		const maxChunk = 4 << 20
		data, err := io.ReadAll(io.LimitReader(w.Chunk, maxChunk+1))
		received = time.Now()
		if err != nil {
			return fmt.Errorf("read Markdown chunk: %w", err)
		}
		if len(data) > maxChunk || !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
			return fmt.Errorf("expected nonempty UTF-8 Markdown up to 4 MiB")
		}
		chunk = strings.Trim(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	}
	var pending []update
	for _, key := range w.ids {
		fixes, ok := changes[key]
		if !ok {
			continue
		}
		text := ""
		if key == id {
			text = chunk
		}
		u, err := w.planUpdate(key, text, fixes)
		if err != nil {
			return fmt.Errorf("advance %s: %w", key, err)
		}
		pending = append(pending, u)
	}
	if len(pending) != len(changes) {
		return fmt.Errorf("unknown entry in --fix or --at")
	}
	if err := w.checkPins(); err != nil {
		return err
	}
	for _, u := range pending {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.commitUpdate(u); err != nil {
			return fmt.Errorf("save range for %s: %w", u.id, err)
		}
		if u.id == id {
			w.recordDrafting(u, received)
		}
	}
	w.Role = "translator"
	w.fixOnly = w.At == ""
	if err := w.next(ctx); err != nil {
		return fmt.Errorf("next translator handoff: %w", err)
	}
	return nil
}

// localizedAuthor finds the most recent trusted credit for this exact source name.
func (w *workflow) localizedAuthor(id, author string) string {
	if strings.TrimSpace(author) == "" {
		return ""
	}
	start, _ := slices.BinarySearch(w.ids, id)
	for i := start - 1; i >= max(0, start-historyEntries); i-- {
		src, dst, ok := w.earlierTranslation(w.ids[i])
		if ok && src.Author == author && strings.TrimSpace(dst.Author) != "" {
			return dst.Author
		}
	}
	return ""
}

// planUpdate checks every requested edit against active feedback before saving any entry.
func (w *workflow) planUpdate(id, chunk string, fixes map[string]string) (update, error) {
	u := update{id: id}
	if w.pin(id, w.To) != "" || w.approved(id, w.pair(id)) {
		return u, fmt.Errorf("already published or approved")
	}
	raw, err := w.stagedSource(id)
	if err != nil {
		return u, err
	}
	src, err := parse(raw)
	if err != nil {
		return u, fmt.Errorf("parse source: %w", err)
	}
	original := blocks.Split(src.body, -1)
	u.raw, u.total = raw, len(original)
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil && !os.IsNotExist(err) {
		return u, fmt.Errorf("read draft: %w", err)
	}
	u.before = draft
	var dst document
	var lines []string
	if draft != nil {
		dst, err = parse(draft)
		if err != nil {
			return u, fmt.Errorf("parse draft: %w", err)
		}
		lines = blocks.Split(dst.body, -1)
	}
	if len(fixes) > 0 {
		active, err := w.activeEdits(id, raw, dst.Title, lines)
		if err != nil {
			return u, err
		}
		for _, e := range active {
			token := w.fixToken(id, raw, e)
			value, ok := fixes[token]
			if !ok {
				continue
			}
			if e.Block == 0 {
				dst.Title = strings.TrimSpace(value)
			} else {
				lines[e.Block-1] = value
			}
			delete(fixes, token)
		}
		if len(fixes) > 0 {
			return u, fmt.Errorf("stale or unknown correction, check the current findings")
		}
	}
	if chunk != "" {
		if w.At != w.position(id, len(lines)+1, raw, draft) {
			return u, fmt.Errorf("stale position, request the next translator range")
		}
		if draft == nil {
			dst, err = parse([]byte(chunk))
			if err != nil {
				return u, fmt.Errorf("read first chunk: %w", err)
			}
			if dst.Author == "" {
				dst.Author = w.localizedAuthor(id, src.Author)
			}
			chunk = dst.body
		}
		first := len(lines) + 1
		lines = append(lines, blocks.Split(chunk, -1)...)
		u.chunk = draftChunk{First: first, Last: len(lines), Words: len(strings.Fields(chunk))}
	}
	if len(lines) > u.total {
		return u, fmt.Errorf("draft exceeds source block count")
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			return u, fmt.Errorf("empty block %d", i+1)
		}
		if unexpectedHeading(original[i], line) {
			return u, fmt.Errorf("block %d: unexpected heading", i+1)
		}
	}
	dst.body = strings.Join(lines, "\n\n")
	u.after, u.count = dst.markdown(), len(lines)
	return u, nil
}

// commitUpdate rechecks the local snapshot before the atomic draft replacement.
func (w *workflow) commitUpdate(u update) error {
	path := w.local(u.id, w.To+".md")
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("check draft: %w", err)
	}
	if !bytes.Equal(current, u.before) || !w.matches(u.id, "frozen", w.sourceRecord(u.id, u.raw)) ||
		!w.matches(u.id, "source.md", string(u.raw)) || !w.matches(u.id, "base", w.base(u.id)) {
		return fmt.Errorf("stale draft or source")
	}
	if err := save(path, u.after); err != nil {
		return fmt.Errorf("write draft: %w", err)
	}
	return w.share(u.id, u.raw, u.after, u.count, u.total, u.count < u.total)
}
