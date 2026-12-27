package translation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// separators reports aligned changes without altering the preview or recording approval.
func (w *workflow) separators() error {
	if w.Entry == "" || w.Input == "" {
		return fmt.Errorf("separators requires --entry and --input comparison directory")
	}
	raw, err := w.readPinned(w.Entry, w.From)
	if err != nil {
		return fmt.Errorf("read original for %s: %w", w.Entry, err)
	}
	// Input names a comparison directory. Never use it as an override tree.
	source := *w
	source.Input = ""
	preview, err := source.reviewedSource(w.Entry, raw)
	if err != nil {
		return fmt.Errorf("verify original preview for %s: %w", w.Entry, err)
	}
	comparison, err := readComparison(w.Input, preview)
	if err != nil {
		return fmt.Errorf("compare editions of %s: %w", w.Entry, err)
	}
	decisions, err := separatorDecisions(w.Decisions, w.Entry, comparison.fingerprint)
	if err != nil {
		return fmt.Errorf("read decisions for %s: %w", w.Entry, err)
	}
	var report strings.Builder
	left, right, count := 0, 0, 0
	for i, row := range comparison.alignment {
		a, b, ok := strings.Cut(row, "\t")
		if !ok || a == "-" && b == "-" {
			return fmt.Errorf("alignment row %d needs two ranges with at least one nonempty side", i+1)
		}
		before, endLeft, err := alignedMarks(comparison.preview, left, a)
		if err != nil {
			return fmt.Errorf("alignment row %d preview: %w", i+1, err)
		}
		after, endRight, err := alignedMarks(comparison.witness, right, b)
		if err != nil {
			return fmt.Errorf("alignment row %d witness: %w", i+1, err)
		}
		if !slices.Equal(before, after) {
			fmt.Fprintf(&report, "%s\t%s\t%s\tpreview %v witness %v", w.Entry, row,
				comparison.fingerprint, describeMarks(before, left), describeMarks(after, right))
			if decisions != nil {
				reason, found := decisions[row]
				if !found {
					return fmt.Errorf("missing decision for %s preview %s witness %s", w.Entry, a, b)
				}
				fmt.Fprintf(&report, "\t%s", reason)
				delete(decisions, row)
			}
			report.WriteByte('\n')
			count++
		}
		left, right = endLeft, endRight
	}
	if left != len(comparison.preview) || right != len(comparison.witness) {
		return fmt.Errorf("incomplete alignment for %s: preview %d/%d, witness %d/%d",
			w.Entry, left, len(comparison.preview), right, len(comparison.witness))
	}
	for row := range decisions {
		return fmt.Errorf("stale decision for %s at %q", w.Entry, row)
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("verify comparison pins: %w", err)
	}
	fmt.Fprintf(&report, "%s: %d preview blocks, %d witness blocks, %d separator difference", w.Entry, left, right, count)
	if count != 1 {
		report.WriteByte('s')
	}
	report.WriteByte('\n')
	if _, err := fmt.Fprint(w.out, report.String()); err != nil {
		return fmt.Errorf("write separator report for %s: %w", w.Entry, err)
	}
	return nil
}

// comparisonLines preserves one-based line numbers while accepting LF and CRLF files.
func comparisonLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// separatorComparison binds the editor's block coordinates to both exact editions.
type separatorComparison struct {
	// preview holds the verified source paragraphs after normalization.
	preview []string
	// witness holds one comparison paragraph per line.
	witness []string
	// alignment lists the original ordered range pairs.
	alignment []string
	// fingerprint identifies the complete comparison for each editorial decision.
	fingerprint string
}

// readComparison checks the exact files before interpreting paragraph coordinates.
func readComparison(dir string, preview []byte) (separatorComparison, error) {
	var metadata struct {
		// URL identifies the readable comparison edition.
		URL string `json:"url"`
		// SHA256 covers the extracted witness including line endings.
		SHA256 string `json:"sha256"`
		// PreviewSHA256 identifies the original Markdown used for alignment.
		PreviewSHA256 string `json:"preview_sha256"`
	}
	data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
	if err != nil {
		return separatorComparison{}, fmt.Errorf("read comparison metadata: %w", err)
	}
	if err := json.Unmarshal(data, &metadata); err != nil {
		return separatorComparison{}, fmt.Errorf("decode comparison metadata: %w", err)
	}
	u, err := url.Parse(metadata.URL)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return separatorComparison{}, fmt.Errorf("require a public witness URL")
	}
	previewHash := sha256.Sum256(preview)
	if fmt.Sprintf("%x", previewHash) != metadata.PreviewSHA256 {
		return separatorComparison{}, fmt.Errorf("preview digest mismatch for %s", dir)
	}
	doc, err := parse(preview)
	if err != nil {
		return separatorComparison{}, fmt.Errorf("parse original preview: %w", err)
	}
	text, err := os.ReadFile(filepath.Join(dir, "text.txt"))
	if err != nil {
		return separatorComparison{}, fmt.Errorf("read witness: %w", err)
	}
	witnessHash := sha256.Sum256(text)
	if fmt.Sprintf("%x", witnessHash) != metadata.SHA256 {
		return separatorComparison{}, fmt.Errorf("witness digest mismatch for %s", dir)
	}
	if !utf8.Valid(text) || len(text) == 0 {
		return separatorComparison{}, fmt.Errorf("require nonempty UTF-8 witness text")
	}
	witness := comparisonLines(text)
	for i, paragraph := range witness {
		if strings.TrimSpace(paragraph) == "" {
			return separatorComparison{}, fmt.Errorf("empty witness paragraph at line %d", i+1)
		}
	}
	alignment, err := os.ReadFile(filepath.Join(dir, "alignment.tsv"))
	if err != nil {
		return separatorComparison{}, fmt.Errorf("read alignment: %w", err)
	}
	// Fixed-width digests preserve the boundaries between the three files.
	alignmentHash := sha256.Sum256(alignment)
	fingerprint := sha256.New()
	fingerprint.Write(previewHash[:])
	fingerprint.Write(witnessHash[:])
	fingerprint.Write(alignmentHash[:])
	return separatorComparison{
		preview:     blocks.Split(doc.body, -1),
		witness:     witness,
		alignment:   comparisonLines(alignment),
		fingerprint: fmt.Sprintf("%x", fingerprint.Sum(nil)),
	}, nil
}

// separatorDecisions indexes only the requested entry in a batch decisions file.
// A nil map means the editor is inspecting differences before recording reasons.
func separatorDecisions(path, id, fingerprint string) (map[string]string, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("expected UTF-8 decisions in %q", path)
	}
	decisions := make(map[string]string)
	for i, line := range comparisonLines(data) {
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, fmt.Errorf("expected five columns on line %d", i+1)
		}
		if fields[0] != id {
			continue
		}
		if fields[3] != fingerprint {
			return nil, fmt.Errorf("stale decision on line %d, comparison fingerprint changed", i+1)
		}
		row := fields[1] + "\t" + fields[2]
		if _, ok := decisions[row]; ok {
			return nil, fmt.Errorf("duplicate decision for %q on line %d", row, i+1)
		}
		reason := strings.TrimSpace(fields[4])
		if reason == "" {
			return nil, fmt.Errorf("empty decision on line %d", i+1)
		}
		decisions[row] = reason
	}
	return decisions, nil
}

// separatorMark compares positions within a group even when earlier gaps shift the edition.
type separatorMark struct {
	// offset counts paragraphs from the first block in this alignment range.
	offset int
	// mark preserves the punctuation, including its length.
	mark string
}

// alignedMarks consumes a contiguous, one-based range or an explicit gap.
// Quoted pauses and trailing punctuation in prose are not standalone breaks.
func alignedMarks(paragraphs []string, covered int, span string) ([]separatorMark, int, error) {
	if span == "-" {
		return nil, covered, nil
	}
	first, last, ranged := strings.Cut(span, "-")
	if !ranged {
		last = first
	}
	end, err := strconv.Atoi(last)
	if err != nil {
		return nil, covered, fmt.Errorf("parse range %q: %w", span, err)
	}
	if first != strconv.Itoa(covered+1) || last != strconv.Itoa(end) || end <= covered || end > len(paragraphs) {
		return nil, covered, fmt.Errorf("invalid range %q, expected block %d of %d or -", span, covered+1, len(paragraphs))
	}
	var marks []separatorMark
	for i, paragraph := range paragraphs[covered:end] {
		mark := strings.TrimSpace(paragraph)
		if mark != "" && strings.TrimFunc(mark, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune("…⋯.。．·—–―-－=＝*_＊~～※•", r)
		}) == "" {
			marks = append(marks, separatorMark{offset: i, mark: mark})
		}
	}
	return marks, end, nil
}

// describeMarks restores each mark's absolute location for the editor.
func describeMarks(marks []separatorMark, covered int) []string {
	parts := make([]string, len(marks))
	for i, mark := range marks {
		parts[i] = fmt.Sprintf("%d:%s", covered+mark.offset+1, mark.mark)
	}
	return parts
}
