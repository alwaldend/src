package translation

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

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

// sourceIssues flags suspect prose without rewriting it.
func sourceIssues(doc document) []string {
	var issues []string
	var debris, latin []int
	chinese := strings.ContainsFunc(doc.body, func(r rune) bool { return unicode.Is(unicode.Han, r) })
	if promotion(doc.Title) || promotion(doc.body) {
		issues = append(issues, "possible site promotion")
	}
	for i, line := range blocks.Split(doc.body, -1) {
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
		issues := sourceIssues(doc)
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
