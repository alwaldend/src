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
	"unicode"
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
	glossary, provisional, err := w.handoffTerms(w.Entry)
	if err != nil {
		return fmt.Errorf("preview terms: %w", err)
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
	var group []string
	known := glossary + "\n" + provisional
	prior := known + "\n" + strings.Join(recent, "\n")
	for index, id := range ids {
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
			if err := w.showContinuity(id, raw, glossary); err != nil {
				return fmt.Errorf("preview context for %s: %w", id, err)
			}
			if err := w.endings(start); err != nil {
				return fmt.Errorf("preview ending before %s: %w", id, err)
			}
			w.showTerms("Glossary", glossary, src.Title+"\n"+strings.Join(lines[:min(len(lines), DefaultRange)], "\n"))
		}
		fmt.Fprintf(w.out, "%s %s (blocks: %d)\n", id, src.Title, len(lines))
		w.showTerms("Provisional", provisional, src.Title+"\n"+src.body)
		for _, term := range recurringTerms(lines, known+"\n"+strings.Join(recent, "\n")) {
			fmt.Fprintf(w.out, "  %s (%d blocks, first %d)\n", term.text, term.count, term.first)
		}
		recent = append(recent, src.body)
		recent = recent[max(0, len(recent)-5):]
		// usageTerms counts lines. Preserve one line per source block.
		for i, line := range lines {
			lines[i] = strings.ReplaceAll(line, "\n", " ")
		}
		group = append(group, strings.Join(lines, "\n"))
		if len(group) == 5 || index == len(ids)-1 {
			if len(group) > 1 {
				w.previewGroup(ids[index+1-len(group):index+1], group, prior)
			}
			group = group[:0]
			prior = known + "\n" + strings.Join(recent, "\n")
		}
	}
	return nil
}

// previewGroup surfaces candidates that recur across entries, including
// names that never meet the within-entry frequency threshold.
func (w *workflow) previewGroup(ids, bodies []string, known string) {
	counts := make(map[string]phrase)
	first := make(map[string]string)
	for i, body := range bodies {
		for text, term := range usageTerms(body, known) {
			if !term.whole && !term.title && !term.speaker && utf8.RuneCountInString(text) < 3 {
				continue
			}
			item := counts[text]
			if item.count == 0 {
				first[text] = ids[i]
				item.text, item.first = text, term.first
			}
			item.count++
			counts[text] = item
		}
	}
	for _, term := range rankedTerms(counts, 2, "") {
		fmt.Fprintf(w.out, "  %s (%d entries, first %s #%d)\n", term.text, term.count, first[term.text], term.first)
	}
}

// phrase records distinct paragraphs containing a candidate, in reading order.
type phrase struct {
	// text is a sequence of two to four Han characters or an explicit title.
	text string
	// first locates the first occurrence in the bilingual view.
	first int
	// last avoids counting repeated occurrences in one paragraph.
	last int
	// count is the number of paragraphs containing the phrase.
	count int
	// whole marks an independent expression in the requested translation range.
	whole bool
	// title identifies a complete work inside Chinese title marks.
	title bool
	// speaker identifies an explicit attribution in the requested range.
	speaker bool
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
	return rankedTerms(phraseCounts(lines), 3, known)
}

// rankedTerms lists at most ten distinct candidates in a stable order.
func rankedTerms(counts map[string]phrase, minimum int, known string) []phrase {
	var ranked []phrase
	for _, term := range counts {
		if term.count >= minimum && !strings.Contains(known, term.text) {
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

// fullName recognizes a possible multiword name, including at a sentence start.
var fullName = regexp.MustCompile(`\p{Lu}\p{Ll}+(?: \p{Lu}\p{Ll}+){1,2}(?:['’]\p{Ll}+)?`)

// usageTitle preserves a named Chinese work beyond the ordinary phrase window.
var usageTitle = regexp.MustCompile(`《(\p{Han}{2,16})》`)

// usageSpeaker identifies the label on a single, complete speech turn.
func usageSpeaker(line string) string {
	if match := directSpeech.FindStringSubmatch(line); match != nil {
		return match[1]
	}
	return ""
}

// commonUsage splits conversational phrases before counting, so their
// substrings and overlaps with adjacent words cannot become examples.
var commonUsage = regexp.MustCompile(`[為为]?什[麼么]|怎[麼么]|甚至|可以|自己|因[為为]|所以|已[經经]|知道|[應应][該该]|可能|[覺觉]得|[開开]始|[然之][後后]|[時时]候|[起出下上回過过][來来]|一下`)

// usageTerms keeps named works out of the sliding phrase window and marks
// speakers and expressions bounded by punctuation or structural particles.
func usageTerms(unlisted, glossary string) map[string]phrase {
	prose := commonUsage.ReplaceAllString(usageTitle.ReplaceAllString(unlisted, " "), " ")
	terms := phraseCounts(strings.Split(prose, "\n"))
	eachPhrase(glossary, func(text string) { delete(terms, text) })
	for _, span := range usageAlias.FindAllString(prose, -1) {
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
	for i, line := range strings.Split(unlisted, "\n") {
		if term, ok := terms[usageSpeaker(line)]; ok {
			term.speaker = true
			terms[term.text] = term
		}
		for _, match := range usageTitle.FindAllStringSubmatch(line, -1) {
			text := match[1]
			if strings.Contains(glossary, text) {
				continue
			}
			term := terms[text]
			if !term.title {
				term = phrase{text: text, first: i + 1, title: true}
			}
			if term.last != i+1 {
				term.count++
				term.last = i + 1
				terms[text] = term
			}
		}
	}
	return terms
}

// usageScore ranks exact titles and attributed names above incidental overlaps.
// A speaker can disappear from the translation, so require evidence of a name
// in the aligned paragraph before relaxing the short-phrase filters.
func (term phrase) usageScore(line, speaker string, length, nameScore int, unlistedName bool) int {
	if term.title {
		return 18 + min(term.count, 2)
	}
	size := utf8.RuneCountInString(term.text)
	score := 2*size + min(term.count, 2) + nameScore
	standalone := strings.Trim(line, "「」『』，。！？、…") == term.text
	if term.whole || standalone {
		score += 2
	}
	initial := strings.HasPrefix(line, term.text)
	final := strings.HasSuffix(strings.TrimRight(line, "。！？」"), term.text)
	if unlistedName && (speaker == term.text || term.speaker && (initial || final)) {
		return score + 7
	}
	shortPrefix := size == 2 && length > 10 && speaker == "" && usageAlias.FindString(line) != term.text
	if unlistedName && initial && term.count > 1 && size <= 3 && !shortPrefix {
		return score + 5
	}
	// A two-character match in a long sentence rarely identifies which name
	// in the translation corresponds to it.
	if size == 2 && (length > 10 || nameScore == 0 && (!standalone || term.count < 2)) {
		return 0
	}
	likelyName := nameScore == 2 && length <= 12 && (initial || final)
	if term.count == 1 && !term.whole && !standalone && !likelyName {
		return 0
	}
	return score
}

// usageHistory gathers evidence only from the trusted pairs for this range.
type usageHistory struct {
	// best retains one compact paragraph per term.
	best map[string]usageExample
	// frequency counts distinct entries mentioning a term.
	frequency map[string]int
	// recurring tracks consistent matches in different contexts.
	recurring map[string]nameEvidence
	// speakers records names seen in explicit attributions outside dialogue.
	speakers map[string]string
	// shared holds compact paragraphs mentioning several possible names.
	shared []usageExample
}

// nameEvidence ties a recurring source phrase to a possible name for ranking.
type nameEvidence struct {
	// name is empty when earlier paragraphs suggest conflicting names.
	name string
	// example is a compact paragraph illustrating the match.
	example usageExample
	// confirmed records a second, independent occurrence.
	confirmed bool
}

// prefer keeps the shortest rendering at the highest score.
func (h *usageHistory) prefer(item usageExample) {
	old := h.best[item.term.text]
	if item.score > old.score || item.score == old.score && len(item.target) < len(old.target) {
		h.best[item.term.text] = item
	}
}

// atBoundary checks that a candidate starts or ends both sides of a pair.
func (item usageExample) atBoundary(name string) bool {
	a := strings.Trim(item.source, "【】。！？")
	b := strings.TrimPrefix(strings.Trim(item.target, "[].!?"), "The ")
	return strings.HasPrefix(a, item.term.text) && strings.HasPrefix(b, name) ||
		strings.HasSuffix(a, item.term.text) && strings.HasSuffix(b, name)
}

// distinctContexts rejects fragments such as a surname followed by the
// same given name in both examples, or a verb attached to the same noun.
func distinctContexts(a, b, text string) bool {
	left, right, _ := strings.Cut(a, text)
	otherLeft, otherRight, _ := strings.Cut(b, text)
	x, _ := utf8.DecodeLastRuneInString(left)
	y, _ := utf8.DecodeLastRuneInString(otherLeft)
	if x == y && unicode.Is(unicode.Han, x) {
		return false
	}
	x, _ = utf8.DecodeRuneInString(right)
	y, _ = utf8.DecodeRuneInString(otherRight)
	return x != y || !unicode.Is(unicode.Han, x)
}

// observe requires different surrounding text and at least one aligned
// boundary before a repeated association can improve the ranking.
func (h *usageHistory) observe(item usageExample, name string) {
	text := item.term.text
	prior, ok := h.recurring[text]
	if !ok {
		h.recurring[text] = nameEvidence{name: name, example: item}
		return
	}
	if prior.name != name {
		h.recurring[text] = nameEvidence{}
		return
	}
	first := prior.example
	if first.target == item.target || !distinctContexts(first.source, item.source, text) ||
		!first.atBoundary(name) && !item.atBoundary(name) {
		return
	}
	prior.confirmed = true
	if len(item.target) < len(first.target) {
		prior.example = item
	}
	h.recurring[text] = prior
}

// collect finds compact aligned examples. Prefer passages containing
// an unfamiliar name over those mentioning only characters already listed.
func (h *usageHistory) collect(terms map[string]phrase, id, glossary string, src, dst document) {
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(a) != len(b) {
		return
	}
	seen := make(map[string]bool)
	for k, line := range a {
		length := utf8.RuneCountInString(line)
		compact := length+utf8.RuneCountInString(b[k]) <= 200
		speaker := usageSpeaker(line)
		narration := b[k]
		if speaker != "" {
			// A name inside the quote can be the addressee.
			narration = quoted.ReplaceAllString(narration, " ")
		}
		nameScore, word := 0, ""
		for _, match := range properName.FindAllStringSubmatch(narration, -1) {
			nameScore = 1
			if !strings.Contains(glossary, match[1]) {
				nameScore, word = 2, match[1]
				break
			}
		}
		names := fullName.FindAllString(narration, 2)
		unlistedName := false
		if len(names) != 0 {
			// In longer narration, a later name may refer to a different subject.
			name := strings.TrimPrefix(names[0], "The ")
			unlisted := !strings.Contains(glossary, name)
			unlistedName = unlisted && (speaker != "" || length <= 12 || strings.HasPrefix(narration, names[0]))
			word = ""
			if len(names) == 1 && unlisted {
				word = name
			} else if compact && len(names) == 2 {
				h.shared = append(h.shared, usageExample{id: id, block: k + 1, source: line, target: b[k]})
			}
		}
		if speaker == "" && word != "" && quoted.MatchString(narration) {
			word = ""
		}
		consider := func(text string, title bool) {
			term, ok := terms[text]
			if !ok || term.title != title {
				return
			}
			if !seen[text] {
				seen[text] = true
				h.frequency[text]++
			}
			if !compact {
				return
			}
			item := usageExample{term, id, k + 1, line, b[k], term.usageScore(line, speaker, length, nameScore, unlistedName)}
			h.prefer(item)
			if title || word == "" {
				return
			}
			if speaker == text && unlistedName {
				if h.speakers[text] == "" {
					h.speakers[text] = word
				}
				return
			}
			if speaker == "" && term.count > 1 {
				h.observe(item, word)
			}
		}
		eachPhrase(line, func(text string) { consider(text, false) })
		for _, match := range usageTitle.FindAllStringSubmatch(line, -1) {
			consider(match[1], true)
		}
	}
}

// bundle prefers one passage covering two independently attributed names.
// Both source labels and both distinct renderings must occur in that pair.
func (h *usageHistory) bundle(terms map[string]phrase) {
	for _, item := range h.shared {
		names := fullName.FindAllString(quoted.ReplaceAllString(item.target, " "), -1)
		var first string
		eachPhrase(item.source, func(text string) {
			name := h.speakers[text]
			if name == "" || !slices.Contains(names, name) {
				return
			}
			if first == "" {
				first = name
			} else if first != name {
				item.term = terms[text]
				item.score = 20
				h.prefer(item)
			}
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
	history := usageHistory{
		best:      make(map[string]usageExample),
		frequency: make(map[string]int),
		recurring: make(map[string]nameEvidence),
		speakers:  make(map[string]string),
	}
	for j := i - 1; j >= max(0, i-historyEntries); j-- {
		src, dst, ok := w.earlierTranslation(w.ids[j])
		if ok {
			history.collect(terms, w.ids[j], glossary, src, dst)
		}
	}
	for _, match := range history.recurring {
		if match.confirmed {
			item := match.example
			item.score = 13 + utf8.RuneCountInString(item.term.text)
			history.prefer(item)
		}
	}
	history.bundle(terms)
	ranked := make([]usageExample, 0, len(history.best))
	for _, example := range history.best {
		example.score -= min(history.frequency[example.term.text]-1, 4)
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
