package translation

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// domainNotice matches only known, isolated domain reminders after folding.
// Other suspected ads require an editorial decision before import.
var domainNotice = regexp.MustCompile("^(?:記住本站域名|記一下我們域名|請記住本站域名|remember)(?:www)?twkan(?:com)?$")

// bracketedNotice limits inline cleanup to the boundaries of one insertion.
var bracketedNotice = regexp.MustCompile(`【[^【】\n]*】|\[[^\[\]\n]*\]`)

// normalizeOriginal leaves metadata and ordinary Markdown byte-identical unless
// a legacy credit or a recognized site reminder needs to move or disappear.
func normalizeOriginal(raw []byte) ([]byte, error) {
	doc, err := parse(raw)
	if err != nil {
		return nil, fmt.Errorf("read original: %w", err)
	}
	text := string(raw)
	if !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(text, "\ufeff")), "---") && doc.Source != "" {
		doc.body = strings.TrimPrefix(doc.body, doc.Title+"\n\n")
		text = string(doc.markdown())
	}
	if promotion(doc.body) {
		clean := bracketedNotice.ReplaceAllStringFunc(doc.body, func(s string) string {
			if domainNotice.MatchString(fold(s)) {
				return ""
			}
			return s
		})
		var kept []string
		for _, block := range blocks.Split(clean, -1) {
			if !standaloneAd(block) && !domainNotice.MatchString(fold(block)) && strings.TrimSpace(block) != "" {
				kept = append(kept, block)
			}
		}
		if len(kept) == 0 {
			return nil, fmt.Errorf("removing site notices would leave an empty chapter")
		}
		if promotion(strings.Join(kept, "\n\n")) {
			return nil, fmt.Errorf("ambiguous site promotion, review original before importing")
		}
		text = strings.ReplaceAll(text, "\r\n", "\n")
		start := strings.LastIndex(text, doc.body)
		if start < 0 {
			return nil, fmt.Errorf("cannot locate original prose")
		}
		text = text[:start] + strings.Join(kept, "\n\n") + text[start+len(doc.body):]
	}
	if promotion(doc.Title) {
		return nil, fmt.Errorf("review promotion in original heading")
	}
	return []byte(text), nil
}

// originalChange binds one proposed source edit to its current pins.
type originalChange struct {
	// id identifies the source record.
	id string
	// data contains the exact reviewed Markdown.
	data []byte
}

// normalize checks the full batch before staging or publishing any edits.
func (w *workflow) normalize(ctx context.Context) error {
	if w.Limit < 1 {
		return fmt.Errorf("limit must be positive")
	}
	if !w.Accept {
		if err := w.scan(ctx); err != nil {
			return err
		}
	}
	count := 0
	var edits []originalChange
	for _, id := range w.ids {
		if count >= w.Limit {
			break
		}
		if w.Entry != "" && id != w.Entry || w.Entry == "" && w.pin(id, w.To) != "" {
			continue
		}
		count++
		raw, err := w.readPinned(id, w.From)
		if err != nil {
			return fmt.Errorf("verify original %s: %w", id, err)
		}
		clean, err := normalizeOriginal(raw)
		if err != nil {
			return fmt.Errorf("normalize %s: %w", id, err)
		}
		if digest(clean) != w.pin(id, w.From) {
			edits = append(edits, originalChange{id, clean})
		}
	}
	if err := w.originals(ctx, "normalize", edits); err != nil {
		return err
	}
	fmt.Fprintf(w.out, "Originals checked: %d, changed: %d\n", count, len(edits))
	return nil
}

// replace takes a supplied correction, retaining the original provenance.
// A source with a published translation requires coordinated revision.
func (w *workflow) replace(ctx context.Context) error {
	id := w.Entry
	if id == "" || w.Input == "" {
		return fmt.Errorf("specify --entry and --input")
	}
	if w.pin(id, w.To) != "" {
		return fmt.Errorf("%s already has a published translation", id)
	}
	raw, err := w.readPinned(id, w.From)
	if err != nil {
		return fmt.Errorf("verify original: %w", err)
	}
	old, err := parse(raw)
	if err != nil {
		return fmt.Errorf("parse original: %w", err)
	}
	doc, err := w.correction(old)
	if err != nil {
		return fmt.Errorf("check correction: %w", err)
	}
	for _, issue := range w.sourceIssues(doc) {
		fmt.Fprintln(w.out, id, issue)
	}
	return w.originals(ctx, "replace", []originalChange{{id, doc.markdown()}})
}

// correction checks provenance and chapter identity for both replacement paths.
func (w *workflow) correction(old document) (document, error) {
	data, err := os.ReadFile(w.Input)
	if err != nil {
		return document{}, fmt.Errorf("read correction: %w", err)
	}
	doc, err := parse(data)
	if err != nil {
		return document{}, fmt.Errorf("parse correction: %w", err)
	}
	u, err := url.Parse(doc.Source)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || old.Source == "" {
		return document{}, fmt.Errorf("require original provenance and a public replacement source URL")
	}
	if doc.Title != old.Title || doc.Author != "" && old.Author != "" && doc.Author != old.Author {
		return document{}, fmt.Errorf("correction title or author differs from original")
	}
	if doc.Author == "" {
		doc.Author = old.Author
	}
	if doc.Kind == "" {
		doc.Kind = old.Kind
	}
	doc.OriginalSource = old.OriginalSource
	if doc.OriginalSource == "" && doc.Source != old.Source {
		doc.OriginalSource = old.Source
	}
	if promotion(doc.Title) || promotion(doc.body) {
		return document{}, fmt.Errorf("review promotion in correction")
	}
	return doc, nil
}

// previewStamp binds the proposed edit to the source pins and the operation that produced it.
func (w *workflow) previewStamp(kind string, edit originalChange) string {
	return kind + "\n" + w.base(edit.id) + digest(edit.data)
}

// verifyPreview checks the preview and its receipt before staging or publishing it.
func (w *workflow) verifyPreview(kind, path string, edit originalChange) error {
	prior, err := os.ReadFile(path + ".review")
	if err != nil {
		return fmt.Errorf("read preview receipt for %s, rerun %s: %w", edit.id, kind, err)
	}
	if string(prior) != w.previewStamp(kind, edit) {
		return fmt.Errorf("stale preview for %s, rerun %s", edit.id, kind)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read preview for %s, rerun %s: %w", edit.id, kind, err)
	}
	if digest(data) != digest(edit.data) {
		return fmt.Errorf("preview differs for %s, rerun %s", edit.id, kind)
	}
	return nil
}

// originals verifies every preview and its base before calling the project writer.
func (w *workflow) originals(ctx context.Context, kind string, edits []originalChange) error {
	if w.Accept != (w.Writer != "") {
		return fmt.Errorf("use both --accept and --writer for source publication")
	}
	for _, edit := range edits {
		path := filepath.Join(w.Work, "originals", edit.id, w.From+".md")
		if w.Accept {
			if err := w.verifyPreview(kind, path, edit); err != nil {
				return fmt.Errorf("verify %s preview: %w", kind, err)
			}
			continue
		}
		if err := save(path, edit.data); err != nil {
			return fmt.Errorf("save preview: %w", err)
		}
		if err := save(path+".review", []byte(w.previewStamp(kind, edit))); err != nil {
			return fmt.Errorf("record preview: %w", err)
		}
		fmt.Fprintln(w.out, "Preview:", path)
	}
	if !w.Accept {
		return nil
	}
	for _, edit := range edits {
		path := filepath.Join(w.Work, "originals", edit.id, w.From+".md")
		if err := w.upload(ctx, edit.id, w.From, path, digest(edit.data)); err != nil {
			return fmt.Errorf("publish original %s: %w", edit.id, err)
		}
		if err := w.recordPins(edit.id); err != nil {
			return fmt.Errorf("record original %s: %w", edit.id, err)
		}
		fmt.Fprintf(w.out, "Published %s/%s.md %s\n", edit.id, w.From, digest(edit.data))
		if err := os.Rename(path, path+".published"); err != nil {
			return fmt.Errorf("retire preview %s: %w", edit.id, err)
		}
		if err := os.Remove(path + ".review"); err != nil {
			return fmt.Errorf("retire stamp %s: %w", edit.id, err)
		}
	}
	return nil
}
