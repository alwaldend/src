package translation

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// preview identifies repeated Han phrases worth checking before the translator
// reaches a new entry. Only the readers decide how to render them.
func (w *workflow) preview(ctx context.Context) error {
	ids, err := w.entryGroup()
	if err != nil {
		return fmt.Errorf("select sources: %w", err)
	}
	glossary, err := os.ReadFile(filepath.Join(w.Book, "glossary.md"))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read glossary: %w", err)
	}
	start, _ := slices.BinarySearch(w.ids, w.Entry)
	recent := make([]string, 0, 5)
	for _, id := range w.ids[max(0, start-5):start] {
		// Earlier sources are optional context. A missing predecessor must
		// not prevent a reviewer from inspecting the selected frozen group.
		var raw []byte
		if w.pin(id, w.To) != "" {
			raw, err = w.readPinned(id, w.From)
		} else {
			raw, err = w.stagedSource(id)
		}
		if err == nil {
			recent = append(recent, string(raw))
		}
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("preview %s: %w", id, err)
		}
		raw, err := w.stagedSource(id)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", id, err)
		}
		src, err := parse(raw)
		if err != nil {
			return fmt.Errorf("parse %s: %w", id, err)
		}
		lines := blocks.Split(src.body, -1)
		if w.Continuity && id == w.Entry {
			if err := w.showContinuity(id, raw, string(glossary)); err != nil {
				return fmt.Errorf("preview context for %s: %w", id, err)
			}
			if err := w.endings(start); err != nil {
				return fmt.Errorf("preview ending before %s: %w", id, err)
			}
			w.showTerms(string(glossary), src.Title+"\n"+strings.Join(lines[:min(len(lines), DefaultRange)], "\n"))
		}
		fmt.Fprintf(w.out, "%s %s (blocks: %d)\n", id, src.Title, len(lines))
		known := string(glossary) + "\n" + strings.Join(recent, "\n")
		for _, term := range recurringTerms(lines, known) {
			fmt.Fprintf(w.out, "  %s (%d blocks, first %d)\n", term.text, term.count, term.first)
		}
		recent = append(recent, src.body)
		recent = recent[max(0, len(recent)-5):]
	}
	return nil
}

// phrase records distinct paragraphs containing a candidate, in reading order.
type phrase struct {
	// text is a sequence of two to four Han characters.
	text string
	// first locates the first occurrence in the bilingual view.
	first int
	// last avoids counting repeated occurrences in one paragraph.
	last int
	// count is the number of paragraphs containing the phrase.
	count int
}

// recurringTerms gives longer phrases priority over fragments with equal support.
func recurringTerms(lines []string, known string) []phrase {
	counts := make(map[string]phrase)
	for i, line := range lines {
		for _, span := range usageAlias.FindAllString(line, -1) {
			chars := []rune(span)
			for start := range chars {
				for n := 2; n <= 4 && start+n <= len(chars); n++ {
					text := string(chars[start : start+n])
					term := counts[text]
					if term.last == i+1 {
						continue
					}
					if term.count == 0 {
						term.text, term.first = text, i+1
					}
					term.count++
					term.last = i + 1
					counts[text] = term
				}
			}
		}
	}
	var ranked []phrase
	for _, term := range counts {
		if term.count >= 3 && !strings.Contains(known, term.text) {
			ranked = append(ranked, term)
		}
	}
	slices.SortFunc(ranked, func(a, b phrase) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(len(b.text), len(a.text)), cmp.Compare(a.first, b.first), cmp.Compare(a.text, b.text))
	})
	var result []phrase
	for _, term := range ranked {
		if slices.ContainsFunc(result, func(other phrase) bool {
			return strings.Contains(other.text, term.text) || strings.Contains(term.text, other.text)
		}) {
			continue
		}
		result = append(result, term)
		if len(result) == 10 {
			break
		}
	}
	return result
}
