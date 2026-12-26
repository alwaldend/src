package translation

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// historyEntries bounds optional lookups to roughly one translation batch.
const historyEntries = 24

// earlierTranslation reads only verified pins or a currently approved local
// pair. Missing, disputed or damaged examples cannot block a new draft.
func (w *workflow) earlierTranslation(id string) (src, dst document, ok bool) {
	var raw, data []byte
	var err error
	if w.pin(id, w.To) != "" {
		raw, err = w.readPinned(id, w.From)
		if err != nil {
			return src, dst, false
		}
		data, err = w.readPinned(id, w.To)
		if err != nil {
			return src, dst, false
		}
	} else {
		pair := w.pair(id)
		if !w.approved(id, pair) {
			return src, dst, false
		}
		flag, err := w.currentObjection(id, pair)
		if err != nil || flag.pending() {
			return src, dst, false
		}
		raw, data = pair.source, pair.target
	}
	src, err = parse(raw)
	if err != nil {
		return src, dst, false
	}
	dst, err = parse(data)
	return src, dst, err == nil
}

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
	// whole marks an independent expression in the requested translation range.
	whole bool
}

// eachPhrase enumerates the same Han sequences for previews and prior usage.
func eachPhrase(line string, visit func(string)) {
	for _, span := range usageAlias.FindAllString(line, -1) {
		chars := []rune(span)
		for start := range chars {
			for n := 2; n <= 4 && start+n <= len(chars); n++ {
				visit(string(chars[start : start+n]))
			}
		}
	}
}

// phraseCounts measures distinct blocks rather than repetitions in one sentence.
func phraseCounts(lines []string) map[string]phrase {
	counts := make(map[string]phrase)
	for i, line := range lines {
		eachPhrase(line, func(text string) {
			term := counts[text]
			if term.last == i+1 {
				return
			}
			if term.count == 0 {
				term.text, term.first = text, i+1
			}
			term.count++
			term.last = i + 1
			counts[text] = term
		})
	}
	return counts
}

// recurringTerms gives longer phrases priority over fragments with equal support.
func recurringTerms(lines []string, known string) []phrase {
	var ranked []phrase
	for _, term := range phraseCounts(lines) {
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

// usageExample identifies one complete aligned paragraph, never an inferred
// word-for-word translation.
type usageExample struct {
	// term records the match in the new range.
	term phrase
	// id identifies the earlier entry.
	id string
	// block is its one-based paragraph number.
	block int
	// source is the original passage containing the match.
	source string
	// target is the verified rendering of the entire passage.
	target string
	// score favors recurring phrases and probable names.
	score int
}

// properName finds capitalized words away from the start of a sentence.
var properName = regexp.MustCompile(`\p{L} (\p{Lu}\p{Ll}+)`)

// commonUsage splits conversational phrases before counting, so their
// substrings and overlaps with adjacent words cannot become examples.
var commonUsage = regexp.MustCompile(`[為为]?什[麼么]|怎[麼么]|甚至|可以|自己|因[為为]|所以|已[經经]|知道|[應应][該该]|可能|[覺觉]得|[開开]始|[然之][後后]|[時时]候|[起出下上回過过][來来]|一下`)

// usageTerms marks expressions bounded by punctuation or structural particles.
// Keep idioms intact even when they contain a negation.
func usageTerms(unlisted, glossary string) map[string]phrase {
	unlisted = commonUsage.ReplaceAllString(unlisted, " ")
	terms := phraseCounts(strings.Split(unlisted, "\n"))
	eachPhrase(glossary, func(text string) { delete(terms, text) })
	for _, span := range usageAlias.FindAllString(unlisted, -1) {
		for _, word := range strings.FieldsFunc(span, func(r rune) bool { return strings.ContainsRune("的地了著着", r) }) {
			if term, ok := terms[word]; ok {
				term.whole = true
				terms[word] = term
			}
		}
	}
	for text, term := range terms {
		size := utf8.RuneCountInString(text)
		if strings.ContainsAny(text, "的了著着這这那個个是在有我你他她它們们就也與与和把") ||
			strings.Contains(text, "不") && (!term.whole || size != 4) ||
			size > 2 && (strings.ContainsAny(text, "還还能從从邊边") || strings.HasSuffix(text, "中") || strings.HasSuffix(text, "面前")) {
			delete(terms, text)
		}
	}
	return terms
}

// collectUsage finds compact aligned examples. Prefer passages containing
// an unfamiliar name over those mentioning only characters already listed.
func collectUsage(best map[string]usageExample, terms map[string]phrase, frequency map[string]int, id, glossary string, src, dst document) {
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(a) != len(b) {
		return
	}
	seen := make(map[string]bool)
	for k, line := range a {
		length := utf8.RuneCountInString(line)
		compact := length+utf8.RuneCountInString(b[k]) <= 200
		nameScore := 0
		for _, match := range properName.FindAllStringSubmatch(b[k], -1) {
			nameScore = 1
			if !strings.Contains(glossary, match[1]) {
				nameScore = 2
				break
			}
		}
		eachPhrase(line, func(text string) {
			term, ok := terms[text]
			if !ok {
				return
			}
			if !seen[text] {
				seen[text] = true
				frequency[text]++
			}
			if !compact {
				return
			}
			size := utf8.RuneCountInString(text)
			// A two-character match in a long sentence rarely identifies
			// which name in the translation corresponds to it.
			standalone := strings.Trim(line, "「」『』，。！？、…") == text
			if size == 2 && (length > 10 || nameScore == 0 && (!standalone || term.count < 2)) {
				return
			}
			// An unrelated name elsewhere in a sentence is weak evidence.
			// Retain compact names at the edges of a short source passage.
			likelyName := nameScore == 2 && length <= 12 && (strings.HasPrefix(line, text) || strings.HasSuffix(strings.TrimRight(line, "。！？」"), text))
			if term.count == 1 && !term.whole && !standalone && !likelyName {
				return
			}
			score := 2*size + min(term.count, 2) + nameScore
			if term.whole || standalone {
				score += 2
			}
			old := best[text]
			if old.score > score || old.score == score && len(old.target) <= len(b[k]) {
				return
			}
			best[text] = usageExample{term, id, k + 1, line, b[k], score}
		})
	}
}

// earlierUsage ranks precedents for unlisted Chinese terms. Broadly shared
// expressions carry less information than those specific to a few entries.
func (w *workflow) earlierUsage(i int, unlisted, glossary string) []usageExample {
	if i == 0 || !usageAlias.MatchString(unlisted) {
		return nil
	}
	terms := usageTerms(unlisted, glossary)
	if len(terms) == 0 {
		return nil
	}
	best := make(map[string]usageExample)
	frequency := make(map[string]int)
	for j := i - 1; j >= max(0, i-historyEntries); j-- {
		src, dst, ok := w.earlierTranslation(w.ids[j])
		if ok {
			collectUsage(best, terms, frequency, w.ids[j], glossary, src, dst)
		}
	}
	ranked := make([]usageExample, 0, len(best))
	for _, example := range best {
		example.score -= min(frequency[example.term.text]-1, 4)
		ranked = append(ranked, example)
	}
	slices.SortFunc(ranked, func(a, b usageExample) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.term.first, b.term.first),
			cmp.Compare(b.id, a.id), cmp.Compare(a.block, b.block), cmp.Compare(a.term.text, b.term.text))
	})
	return ranked
}

// showHistory offers complete bilingual paragraphs once per sequence of
// advances. Only a matching input cursor can inherit the optional receipt.
// A fresh next after a restart or compaction always restores the best examples.
func (w *workflow) showHistory(i int, unlisted, glossary, at string) {
	const maxExamples = 2
	const maxRecent = 256
	path := filepath.Join(w.Work, "earlier-usage")
	var recent []string
	if w.At != "" {
		if data, err := os.ReadFile(path); err == nil {
			if keys, ok := strings.CutPrefix(string(data), w.At+"\n"); ok {
				recent = strings.Fields(keys)
			}
		}
	}
	var shown []usageExample
	for _, item := range w.earlierUsage(i, unlisted, glossary) {
		if slices.ContainsFunc(shown, func(old usageExample) bool {
			return strings.Contains(old.source, item.term.text) || strings.Contains(item.source, old.term.text)
		}) {
			continue
		}
		key := digest([]byte(item.source + "\x00" + item.target))
		if slices.Contains(recent, key) {
			continue
		}
		if len(shown) == 0 {
			fmt.Fprintln(w.out, "Earlier usage (examples only):")
		}
		fmt.Fprintf(w.out, "  %s (%s #%d) %s → %s\n", item.term.text, item.id, item.block, item.source, item.target)
		shown = append(shown, item)
		recent = append(recent, key)
		if len(shown) == maxExamples {
			break
		}
	}
	if len(recent) > 0 {
		recent = recent[max(0, len(recent)-maxRecent):]
		if err := save(path, []byte(at+"\n"+strings.Join(recent, "\n"))); err != nil {
			fmt.Fprintln(w.out, "Earlier examples may repeat:", err)
		}
	}
}
