package translation

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// concordance searches only the requested entries, without recording a reading.
func (w *workflow) concordance(ctx context.Context) error {
	ids, err := w.entryGroup()
	if err != nil {
		return fmt.Errorf("select entries: %w", err)
	}
	if len(w.Terms) == 0 {
		return fmt.Errorf("specify at least one --term")
	}
	terms := make([]string, len(w.Terms))
	for i, term := range w.Terms {
		if strings.TrimSpace(term) == "" {
			return fmt.Errorf("--term cannot be blank")
		}
		terms[i] = strings.ToLower(term)
	}
	total := 0
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("search %s: %w", id, err)
		}
		n, err := w.searchEntry(id, terms)
		if err != nil {
			return fmt.Errorf("search %s: %w", id, err)
		}
		total += n
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("verify concordance pins: %w", err)
	}
	unit := "entries"
	if len(ids) == 1 {
		unit = "entry"
	}
	if _, err := fmt.Fprintf(w.out, "Matches: %d in %d %s\n", total, len(ids), unit); err != nil {
		return fmt.Errorf("write match count: %w", err)
	}
	return nil
}

// searchText prefers a revision staged against current pins. A completed
// publication leaves receipts under the previous pins, so use the rebuilt
// files then. A shared draft must still belong to this exact frozen source.
func (w *workflow) searchText(id string) ([]byte, []byte, string, error) {
	if w.pin(id, w.To) != "" && !w.matches(id, "base", w.base(id)) {
		source, err := w.readPinned(id, w.From)
		if err != nil {
			return nil, nil, "", fmt.Errorf("read published original: %w", err)
		}
		target, err := w.readPinned(id, w.To)
		if err != nil {
			return nil, nil, "", fmt.Errorf("read published translation: %w", err)
		}
		return source, target, "published", nil
	}
	source, err := w.stagedSource(id)
	if err != nil {
		return nil, nil, "", fmt.Errorf("read frozen original: %w", err)
	}
	pair := w.pair(id)
	if bytes.Equal(pair.source, source) && pair.target != nil {
		if w.approved(id, pair) {
			return source, pair.target, "approved", nil
		}
		return source, pair.target, "validated", nil
	}
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return nil, nil, "", fmt.Errorf("read draft: %w", err)
	}
	key := w.findingKey(id, draft, source)
	if !w.matches(id, "submission", key) && !w.matches(id, "chunk", key) {
		return nil, nil, "", fmt.Errorf("submit the current draft against this source first")
	}
	return source, draft, "draft", nil
}

// searchEntry counts matching blocks once and prints each with at most one
// aligned neighbor on either side. An unfinished draft always reports coverage.
func (w *workflow) searchEntry(id string, terms []string) (int, error) {
	raw, data, state, err := w.searchText(id)
	if err != nil {
		return 0, fmt.Errorf("load pair: %w", err)
	}
	src, err := parse(raw)
	if err != nil {
		return 0, fmt.Errorf("parse original: %w", err)
	}
	dst, err := parse(data)
	if err != nil {
		return 0, fmt.Errorf("parse translation: %w", err)
	}
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(b) > len(a) || len(b) < len(a) && state != "draft" {
		return 0, fmt.Errorf("block count mismatch: source %d, translation %d", len(a), len(b))
	}
	if state == "draft" {
		state = fmt.Sprintf("draft %d/%d", len(b), len(a))
	}
	hits := make([]bool, len(b))
	count := 0
	for i := range b {
		source, target := strings.ToLower(a[i]), strings.ToLower(b[i])
		for _, term := range terms {
			if strings.Contains(source, term) || strings.Contains(target, term) {
				hits[i] = true
				count++
				break
			}
		}
	}
	if count == 0 && len(b) == len(a) {
		return 0, nil
	}
	if _, err := fmt.Fprintf(w.out, "%s (%s)\n", id, state); err != nil {
		return 0, fmt.Errorf("write entry: %w", err)
	}
	for i, hit := range hits {
		mark := " "
		if hit {
			mark = "*"
		} else if (i == 0 || !hits[i-1]) && (i+1 == len(hits) || !hits[i+1]) {
			continue
		}
		if _, err := fmt.Fprintf(w.out, "%s[%d] %s\n     %s\n", mark, i+1, a[i], b[i]); err != nil {
			return 0, fmt.Errorf("write block %d: %w", i+1, err)
		}
	}
	return count, nil
}

// ranges formats sorted block positions compactly without hiding gaps.
func ranges(indices []int) string {
	var parts []string
	for len(indices) > 0 {
		i := 1
		for i < len(indices) && indices[i] == indices[i-1]+1 {
			i++
		}
		part := strconv.Itoa(indices[0])
		if i > 1 {
			part += "-" + strconv.Itoa(indices[i-1])
		}
		parts = append(parts, part)
		indices = indices[i:]
	}
	return strings.Join(parts, ",")
}

// isolated marks potential OCR debris. Numbers can be legitimate prose.
var isolated = regexp.MustCompile(`^(?:[0-9？?]{1,3}|[」』][+?!！？」]{1,8})$`)

// latinFragment finds short stray tokens and detached prefixes in Chinese prose.
var latinFragment = regexp.MustCompile(`^[a-zA-Z]{3,12}(?:$|\s+[.。]\s*[「『“\p{Han}])`)

// substitutions are recurring damaged sequences from the imported serial.
var substitutions = regexp.MustCompile("這外|那外|是是|有沒|許少|臉下|消失是見|莫寧裕|需櫻|伶前|禁門|死瓷")

// traditionalCues requires a grammatical context for ambiguous characters.
// In particular, 王后 and 影后 are titles, 于 can be a surname, and 里 can
// denote a distance or village. Only flag likely locatives for review.
var traditionalCues = regexp.MustCompile(
	`[什甚怎這那多要]么|` +
		`(?:[最事然之以了]|[身鬼虛]影|成仙|練武|屍妖|聊天|聊完天|(?:成為|成就|拜為|成|為)龍王)后|后座|` +
		`(?:[屬處過出落聚至]|相當|不同)于|` +
		`[這那哪家屋室包兜眸塘堂宅廳鍋樓書缸盆桶墓篷口眼心手水夢袋箱櫃房車店床林籠杯瓶屜耳嘴寺廟廂]里|` +
		`(?:腦海|現實|記憶|視角|目光|眼睛|喉嚨|學校|營地|電話|院子|棺材|住在村|回到村)里|` +
		`往村里走|里[面頭邊]|里里外外|` +
		`(?:一口|敲|撞|歸氣)鍾|擅制器|穩穩噹噹|禁製造詣|` +
		`(?:感知|氣息|修為|力量|對手)被?壓製得`)

// traditionalExceptions protects names, titles and mileage across word boundaries.
var traditionalExceptions = regexp.MustCompile(`后[羿宮]|[皇太王]后座|于(?:先生|女士|小姐)|里[長程民]`)

// traditionalMatches masks exceptions only in the transient search text.
func traditionalMatches(text string) []string {
	if !strings.ContainsAny(text, "么后于里鍾制噹製") {
		return nil
	}
	return traditionalCues.FindAllString(traditionalExceptions.ReplaceAllString(text, " "), -1)
}

// traditionalSuggestion renders only the matched phrase in a diagnostic.
var traditionalSuggestion = strings.NewReplacer(
	"么", "麼", "后", "後", "于", "於", "里", "裡",
	"鍾", "鐘", "擅制器", "擅製器", "穩穩噹噹", "穩穩當當",
	"禁製造詣", "禁制造詣", "壓製得", "壓制得",
)

// traditionalIssues groups repeated phrases by their one-based prose positions.
func traditionalIssues(title string, paragraphs []string) []string {
	var issues []string
	for _, cue := range traditionalMatches(title) {
		issues = append(issues, fmt.Sprintf("check Traditional spelling %s → %s in title", cue, traditionalSuggestion.Replace(cue)))
	}
	positions := make(map[string][]int)
	for i, line := range paragraphs {
		for _, cue := range traditionalMatches(line) {
			seen := positions[cue]
			if len(seen) == 0 || seen[len(seen)-1] != i+1 {
				positions[cue] = append(seen, i+1)
			}
		}
	}
	for _, cue := range slices.Sorted(maps.Keys(positions)) {
		issues = append(issues, fmt.Sprintf("check Traditional spelling %s → %s at %s", cue, traditionalSuggestion.Replace(cue), ranges(positions[cue])))
	}
	return issues
}

// sourceIssues flags suspect prose without rewriting it.
func (w *workflow) sourceIssues(doc document) []string {
	var issues []string
	var debris, latin []int
	chinese := strings.ContainsFunc(doc.body, func(r rune) bool { return unicode.Is(unicode.Han, r) })
	if promotion(doc.Title) || promotion(doc.body) {
		issues = append(issues, "possible site promotion")
	}
	paragraphs := blocks.Split(doc.body, -1)
	if tag := strings.ToLower(w.From); tag == "zh-hant" || strings.HasPrefix(tag, "zh-hant-") {
		issues = append(issues, traditionalIssues(doc.Title, paragraphs)...)
	}
	for i, line := range paragraphs {
		if i == 0 && strings.TrimLeft(line, "# ") == doc.Title {
			issues = append(issues, "repeated heading")
		}
		if isolated.MatchString(line) {
			debris = append(debris, i+1)
		}
		if chinese && latinFragment.MatchString(line) {
			latin = append(latin, i+1)
		}
	}
	if len(debris) > 0 {
		issues = append(issues, "isolated digits or punctuation at "+ranges(debris))
	}
	if len(latin) > 0 {
		issues = append(issues, "possible Latin fragments at "+ranges(latin))
	}
	if n := len(substitutions.FindAllStringIndex(doc.body, -1)); n >= 6 {
		issues = append(issues, fmt.Sprintf("possible substitutions (%d cues)", n))
	}
	return issues
}

// scan compares substantial normalized paragraphs, including earlier published
// sources as context for the first entry in the next batch.
func (w *workflow) scan(ctx context.Context) error {
	if w.Limit < 0 {
		return fmt.Errorf("negative scan limit")
	}
	seen := map[string]string{}
	count, flagged := 0, 0
	var headings []int
	for pos, id := range w.ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("scan %s: %w", id, err)
		}
		if w.Limit > 0 && count >= w.Limit {
			break
		}
		raw, err := w.readPinned(id, w.From)
		if err != nil {
			return fmt.Errorf("scan %s: %w", id, err)
		}
		doc, err := parse(raw)
		if err != nil {
			return fmt.Errorf("scan %s: %w", id, err)
		}
		selected := w.Entry == id || w.Entry == "" && (w.Limit == 0 || w.pin(id, w.To) == "")
		hits := map[string][]int{}
		unique := map[string]int{}
		for i, line := range blocks.Split(doc.body, -1) {
			k := fold(line)
			if utf8.RuneCountInString(k) < 16 {
				continue
			}
			if _, ok := unique[k]; ok {
				continue
			}
			unique[k] = i + 1
			if prev := seen[k]; prev != "" {
				hits[prev] = append(hits[prev], i+1)
			}
		}
		for k := range unique {
			seen[k] = id
		}
		if !selected {
			continue
		}
		count++
		issues := w.sourceIssues(doc)
		for prev, ids := range hits {
			if len(ids) >= 5 || len(ids) > 0 && len(ids) == len(unique) {
				issues = append(issues, fmt.Sprintf("overlaps %s (%d/%d substantial blocks, first %d, last %d)", prev, len(ids), len(unique), ids[0], ids[len(ids)-1]))
			}
		}
		if len(issues) > 0 {
			var details []string
			for _, issue := range issues {
				if issue == "repeated heading" && fmt.Sprintf("%04d", pos+1) == id {
					headings = append(headings, pos+1)
				} else {
					details = append(details, issue)
				}
			}
			if len(details) > 0 {
				sort.Strings(details)
				fmt.Fprintf(w.out, "%s: %s\n", id, strings.Join(details, "; "))
			}
			flagged++
		}
		if w.Entry != "" {
			break
		}
	}
	if len(headings) > 0 {
		fmt.Fprintf(w.out, "Entries with a repeated heading (%d): %s\n", len(headings), ranges(headings))
	}
	fmt.Fprintf(w.out, "Scanned: %d, flagged: %d\n", count, flagged)
	return nil
}
