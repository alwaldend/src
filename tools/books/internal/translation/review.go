package translation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
	"golang.org/x/text/unicode/norm"
)

// document holds the chapter header separately from its aligned prose.
type document struct {
	// Title preserves the actual heading rather than deriving one from an entry ID.
	Title string `yaml:"title"`
	// Kind distinguishes an author note with an arbitrary heading from a chapter.
	Kind string `yaml:"kind"`
	// Source records provenance without a visible promotional link.
	Source string `yaml:"source"`
	// OriginalSource retains provenance for a corrected edition.
	OriginalSource string `yaml:"original_source"`
	// Author optionally carries a localized credit.
	Author string `yaml:"author"`
	// body contains prose without the optional leading heading.
	body string
}

// blocks separates Markdown paragraphs without splitting wrapped lines.
var blocks = regexp.MustCompile("\\n[ \\t]*\\n(?:[ \\t]*\\n)*")

// attribution matches the old linked book and author credit after the heading.
var attribution = regexp.MustCompile(`^\[([^\]]+) · ([^\]]+)\]\((https?://[^\s)]+)\)$`)

// parse handles prepared YAML chapters and heading-only legacy Markdown.
func parse(data []byte) (document, error) {
	var d document
	if !utf8.Valid(data) {
		return d, fmt.Errorf("invalid UTF-8")
	}
	s := strings.Trim(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"), "\n")
	if header, ok := strings.CutPrefix(s, "---\n"); ok {
		meta, rest, found := strings.Cut(header, "\n---\n")
		if !found {
			return d, fmt.Errorf("unclosed chapter metadata")
		}
		if err := yaml.Unmarshal([]byte(meta), &d); err != nil {
			return d, fmt.Errorf("read metadata: %w", err)
		}
		s = strings.Trim(rest, "\n")
	}
	if strings.HasPrefix(s, "# ") {
		heading, rest, _ := strings.Cut(s, "\n")
		title := strings.TrimSpace(heading[2:])
		if d.Title != "" && d.Title != title {
			return d, fmt.Errorf("heading disagrees with title")
		}
		d.Title = title
		s = strings.Trim(rest, "\n")
	}
	first, rest, _ := strings.Cut(s, "\n")
	if m := attribution.FindStringSubmatch(first); m != nil && d.Source == "" {
		d.Author, d.Source = m[2], m[3]
		s = strings.Trim(rest, "\n")
	}
	d.body = s
	if strings.TrimSpace(d.Title) == "" || strings.ContainsAny(d.Title, "\r\n") || strings.TrimSpace(s) == "" {
		return d, fmt.Errorf("need a chapter title and nonempty body")
	}
	return d, nil
}

// markdown emits a consistent chapter for the book title resolver.
func (d document) markdown() []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: %s\n", strconv.Quote(d.Title))
	if d.Kind != "" {
		fmt.Fprintf(&b, "kind: %s\n", strconv.Quote(d.Kind))
	}
	if d.Author != "" {
		fmt.Fprintf(&b, "author: %s\n", strconv.Quote(d.Author))
	}
	if d.Source != "" {
		fmt.Fprintf(&b, "source: %s\n", strconv.Quote(d.Source))
	}
	if d.OriginalSource != "" {
		fmt.Fprintf(&b, "original_source: %s\n", strconv.Quote(d.OriginalSource))
	}
	fmt.Fprintf(&b, "---\n\n# %s\n\n%s\n", d.Title, d.body)
	return []byte(b.String())
}

// prepare materializes a verified reference and leaves existing drafts intact.
func (w *workflow) prepare(id string) error {
	pinned, err := w.readPinned(id, w.From)
	if err != nil {
		return fmt.Errorf("load original: %w", err)
	}
	src, err := parse(pinned)
	if err != nil {
		return fmt.Errorf("parse original: %w", err)
	}
	staged := pinned
	if w.Input == "" {
		clean, err := normalizeOriginal(pinned)
		if err != nil {
			return fmt.Errorf("check original: %w", err)
		}
		if digest(clean) != digest(pinned) {
			return fmt.Errorf("run normalize and inspect the preview before preparing %s", id)
		}
		if prev, err := os.ReadFile(w.local(id, "source.md")); err == nil && w.matches(id, "correction", w.base(id)+digest(prev)) {
			return fmt.Errorf("preserve staged correction for %s, supply --input to restage", id)
		}
	} else {
		if w.Entry == "" {
			return fmt.Errorf("prepare --input requires --entry")
		}
		src, err = w.correction(src)
		if err != nil {
			return fmt.Errorf("check paired correction: %w", err)
		}
		staged = src.markdown()
	}
	for _, issue := range w.sourceIssues(src) {
		fmt.Fprintln(w.out, id, issue)
	}
	dir := w.local(id, "")
	if _, err := os.Stat(dir); err == nil && !w.matches(id, "base", w.base(id)) {
		published, readErr := os.ReadFile(w.local(id, "ready.md"))
		draft, draftErr := os.ReadFile(w.local(id, w.To+".md"))
		prior, baseErr := os.ReadFile(w.local(id, "base"))
		parts := strings.Split(string(prior), "\n")
		samePair := baseErr == nil && len(parts) == 7 && parts[0] == w.Book && parts[1] == id && parts[2] == w.From && parts[4] == w.To
		sameSource := samePair && (parts[3] == w.pin(id, w.From) || w.matches(id, "source.md", string(pinned)))
		prev, srcErr := os.ReadFile(w.local(id, "source.md"))
		oldReview := string(prior) + digest(draft) + "\n" + digest(published)
		previous := w.validationRecord(id, string(prior), draft, published, prev)
		unchanged := readErr == nil && draftErr == nil && digest(published) == w.pin(id, w.To) &&
			(w.matches(id, "review", oldReview) || srcErr == nil && w.matches(id, "review", previous))
		if w.Entry == "" || !sameSource || !unchanged {
			return fmt.Errorf("stale workspace %s, preserve the draft and prepare in fresh scratch", dir)
		}
	}
	var priorFrozen []byte
	if w.Input != "" {
		priorFrozen, _ = os.ReadFile(w.local(id, "frozen"))
		if err := w.stageRepair(id, staged, priorFrozen); err != nil {
			return fmt.Errorf("prepare revised review: %w", err)
		}
	}
	if err := w.freezeSource(id, staged, w.Input != ""); err != nil {
		return fmt.Errorf("prepare handoff: %w", err)
	}
	if w.Input != "" {
		w.preserveDrafting(id, priorFrozen)
	}
	draft := w.local(id, w.To+".md")
	if _, err := os.Stat(draft); os.IsNotExist(err) && w.pin(id, w.To) != "" {
		old, err := w.readPinned(id, w.To)
		if err != nil {
			return fmt.Errorf("read revision: %w", err)
		}
		// Only the freshly copied published draft may inherit a changed URL.
		// Keep local drafts intact and validate their explicit credits normally.
		if w.Input != "" {
			translation, err := parse(old)
			if err != nil {
				return fmt.Errorf("parse published revision: %w", err)
			}
			if translation.Source != src.Source || translation.OriginalSource != src.OriginalSource {
				translation.Source, translation.OriginalSource = src.Source, src.OriginalSource
				old = translation.markdown()
			}
		}
		if err := save(draft, old); err != nil {
			return fmt.Errorf("stage revision: %w", err)
		}
	}
	fmt.Fprintf(w.out, "Entry: %s %s\nSource: %s\nDraft: %s\nGlossary: %s\n", id, src.Title, w.local(id, "source.md"), draft, filepath.Join(w.Book, "glossary.md"))
	for i, key := range w.ids {
		if key != id || i == 0 {
			continue
		}
		fmt.Fprintln(w.out, "Previous:", w.translationPath(w.ids[i-1]))
		for j := i - 1; j >= 0; j-- {
			raw, err := w.stagedSource(w.ids[j])
			if err != nil {
				raw, err = w.readPinned(w.ids[j], w.From)
			}
			if err != nil {
				break
			}
			doc, err := parse(raw)
			if err != nil {
				break
			}
			if !doc.isAuthorNote() {
				if j < i-1 {
					fmt.Fprintln(w.out, "Previous narrative:", w.translationPath(w.ids[j]))
				}
				break
			}
		}
		break
	}
	return nil
}

// authorNote recognizes explicit headings only. Unfamiliar titles remain in sequence.
var authorNote = regexp.MustCompile("(?i)^(?:上架感言|作者的話|作者的话|作者有話說|作者有话说|(?:a )?(?:note from the author|author['’]s note))([！!。.:： —-]|$)")

// isAuthorNote honors explicit metadata and recognizes older heading-only notes.
func (d document) isAuthorNote() bool {
	return d.Kind == "author-note" || d.Kind == "" && authorNote.MatchString(d.Title)
}

// translationPath locates the local handoff for a prepared predecessor,
// even if the translator has not yet finished writing it.
func (w *workflow) translationPath(id string) string {
	path := w.local(id, "ready.md")
	if w.pin(id, w.To) == "" && w.matches(id, "base", w.base(id)) {
		return path
	}
	if last, err := os.ReadFile(path); err == nil && (digest(last) == w.pin(id, w.To) || w.pair(id).target != nil) {
		return path
	}
	return filepath.Join("bazel-bin", w.Book, id, w.To+".md")
}

// promo identifies known site boilerplate after folding stylized characters.
var promo = regexp.MustCompile("twkan|記住本站|全網首發|記一下我們域名|無錯章節|[台臺]灣小[說説]網")

// promotion folds spaced and stylized domains while ignoring source metadata.
func promotion(line string) bool {
	if strings.Contains(line, "原文在看") {
		for _, block := range blocks.Split(line, -1) {
			if standaloneAd(block) {
				return true
			}
		}
	}
	return promo.MatchString(fold(line))
}

// standaloneAd requires the whole paragraph so dialogue and quoted examples survive.
func standaloneAd(block string) bool {
	switch strings.TrimSpace(block) {
	case "原文在看！", "原文在看!":
		return true
	}
	return false
}

// fold reduces decorative site spellings to lowercase letters and digits.
func fold(line string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, norm.NFKD.String(line))
}

// unexpectedHeading detects an extra H1 while preserving repeated headings in the source.
func unexpectedHeading(source, target string) bool {
	return strings.HasPrefix(target, "# ") && !strings.HasPrefix(source, "# ")
}

// assessment holds the parsed pair, publication metadata and exact validation findings.
type assessment struct {
	// src retains the frozen original's metadata and text.
	src document
	// dst includes the provenance and kind used when staging the translation.
	dst document
	// issues lists actionable diagnostics in block order.
	issues []string
	// aligned gives the coordinated reviewer one excerpt per flagged block.
	aligned []string
}

// readGlossary validates optional tables before presentation or review.
func readGlossary(path string) (string, [][2]string, error) {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", nil, fmt.Errorf("read glossary: %w", err)
	}
	text := string(data)
	terms, err := parseGlossary(path, text)
	if err != nil {
		return "", nil, fmt.Errorf("parse glossary: %w", err)
	}
	return text, terms, nil
}

// parseGlossary pairs parallel lists and keeps commas in translations of a single source.
func parseGlossary(path, text string) ([][2]string, error) {
	var terms [][2]string
	for n, line := range strings.Split(text, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || cells[0] != "" {
			continue
		}
		left, right := strings.TrimSpace(cells[1]), strings.Trim(strings.TrimSpace(cells[2]), "_*")
		if left == "" || strings.HasPrefix(left, "-") || left == "Source" {
			continue
		}
		sources := strings.Split(left, ", ")
		if len(sources) == 1 {
			if right != "" {
				terms = append(terms, [2]string{left, right})
			}
			continue
		}
		targets := strings.Split(right, ", ")
		if len(sources) != len(targets) {
			return nil, fmt.Errorf("%s:%d: ambiguous mapping for %q: give each source a target or use separate rows", path, n+1, left)
		}
		for i, source := range sources {
			source, target := strings.TrimSpace(source), strings.TrimSpace(targets[i])
			if source == "" || target == "" {
				return nil, fmt.Errorf("%s:%d: empty source or target in pair %d", path, n+1, i+1)
			}
			terms = append(terms, [2]string{source, target})
		}
	}
	return terms, nil
}

// inspect checks aligned prose and reports ambiguous differences for human review.
func (w *workflow) inspect(result *assessment) error {
	src, dst := result.src, result.dst
	if promotion(src.Title) || promotion(dst.Title) {
		return fmt.Errorf("possible site promotion in heading")
	}
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(a) != len(b) {
		return fmt.Errorf("block count mismatch: source %d, translation %d", len(a), len(b))
	}
	_, terms, err := readGlossary(filepath.Join(w.Book, "glossary.md"))
	if err != nil {
		return fmt.Errorf("check translation terms: %w", err)
	}
	seen := map[string]int{}
	english := strings.EqualFold(strings.Split(w.To, "-")[0], "en")
	if english && strings.ContainsFunc(dst.Title, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return fmt.Errorf("untranslated Chinese heading")
	}
	routine := alternatingSpeakers(a, b, terms)
	for i, line := range b {
		if unexpectedHeading(a[i], line) {
			return fmt.Errorf("block %d: unexpected heading", i+1)
		}
		if _, target, ok := strings.Cut(line, "]("); ok && !strings.Contains(target, ")") {
			return fmt.Errorf("block %d: incomplete Markdown link", i+1)
		}
		if promotion(line) || promotion(a[i]) {
			return fmt.Errorf("block %d: possible site promotion", i+1)
		}
		if english && strings.ContainsFunc(line, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			return fmt.Errorf("block %d: untranslated Chinese", i+1)
		}
		start := len(result.issues)
		warn := func(msg string) {
			item := fmt.Sprintf("Review block %d: %s", i+1, msg)
			result.issues = append(result.issues, item)
		}
		if strings.EqualFold(strings.Split(w.From, "-")[0], "zh") &&
			(latinFragment.MatchString(a[i]) || isolated.MatchString(a[i]) && strings.Trim(line, "“”\"… .") == "") {
			warn("possible OCR fragment, verify the original")
		}
		if strings.Count(a[i], "](") != strings.Count(line, "](") {
			warn("link count changed")
		}
		if utf8.RuneCountInString(a[i]) >= 40 && len(strings.Fields(line)) < 4 && english {
			warn("unusually short translation")
		}
		w.checkMeaning(a[i], line, terms, i+1, english, routine[i], warn)
		if english && strings.EqualFold(strings.Split(w.From, "-")[0], "zh") {
			if clue := dialogueClue(a, b, i); clue != "" {
				warn(clue)
			}
		}
		if j, ok := seen[line]; ok && a[j] != a[i] && len(strings.Fields(line)) >= 6 {
			warn(fmt.Sprintf("repeats block %d", j+1))
		}
		if w.Next && len(result.issues) > start {
			result.aligned = append(result.aligned, fmt.Sprintf("[%d] %s\n    %s", i+1, a[i], line))
		}
		seen[line] = i
	}
	return nil
}

// sourceRecord binds the handoff to the publication mode as well as the bytes.
func (w *workflow) sourceRecord(id string, raw []byte) string {
	stamp := w.base(id) + digest(raw)
	if w.matches(id, "correction", stamp) {
		return stamp + "\npaired"
	}
	return stamp
}

// stagedSource verifies the local handoff without fetching or rebuilding the book.
func (w *workflow) stagedSource(id string) ([]byte, error) {
	if !w.matches(id, "base", w.base(id)) {
		return nil, fmt.Errorf("prepare this entry against current pins first")
	}
	raw, err := os.ReadFile(w.local(id, "source.md"))
	if err != nil {
		return nil, fmt.Errorf("read staged source: %w", err)
	}
	stamp, err := os.ReadFile(w.local(id, "frozen"))
	if os.IsNotExist(err) {
		// Work prepared by older versions has no local handoff receipt.
		if w.matches(id, "correction", w.base(id)+digest(raw)) {
			return raw, nil
		}
		original, err := w.readPinned(id, w.From)
		if err != nil {
			return nil, fmt.Errorf("read previous source: %w", err)
		}
		src, err := parse(original)
		if err != nil {
			return nil, fmt.Errorf("parse previous source: %w", err)
		}
		if digest(raw) == digest(src.markdown()) {
			return raw, nil
		}
	} else if err == nil && string(stamp) == w.sourceRecord(id, raw) {
		return raw, nil
	}

	return nil, fmt.Errorf("changed reference, prepare again")
}

// through identifies a readable prefix, including the frozen source and translated title.
// Blank lines separate blocks in both the working draft and rendered Markdown.
func (w *workflow) through(id string, source []byte, target document, lines []string) string {
	key := digest(source) + "\n" + strconv.Quote(target.Title)
	// A published revision can inherit coverage only with the same author.
	// During initial drafting the final decision separately checks metadata.
	if w.pin(id, w.To) != "" && target.Author != "" {
		key += " " + strconv.Quote(target.Author)
	}
	key += "\n" + strings.Join(lines, "\n\n")
	return fmt.Sprintf("Through %d: %s", len(lines), digest([]byte(key)))
}

// checkpoint saves only the inspected wording. A concurrent edit remains visible on resume.
func (w *workflow) checkpoint(id string, source []byte, target document, lines []string) error {
	var inspected []string
	if w.Role == "reviewer" {
		shown, err := w.readPrefix(id, "reader.displayed", source, target, w.Checkpoint)
		if err != nil {
			return err
		}
		if len(shown) > len(lines) {
			return fmt.Errorf("draft shorter than displayed checkpoint, reconcile the removed blocks")
		}
		inspected = shown
	} else {
		count, _, _ := strings.Cut(strings.TrimPrefix(w.Checkpoint, "Through "), ": ")
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 || n > len(lines) || w.through(id, source, target, lines[:n]) != w.Checkpoint {
			return fmt.Errorf("checkpoint mismatch, recheck the draft against the frozen source")
		}
		inspected = lines[:n]
	}
	if len(w.Findings) > 0 {
		if w.approved(id, w.pair(id)) {
			return fmt.Errorf("cannot request edits on an approved pair")
		}
		// Check new requests against the inspected range, but merge existing ones
		// against the entire current draft so a shorter range cannot retire them.
		var current []string
		for _, item := range w.Findings {
			index, _, _ := strings.Cut(item, "=")
			n, err := strconv.Atoi(index)
			if err != nil || n < 0 || n > len(inspected) {
				return fmt.Errorf("expected a finding for blocks 0 to %d", len(inspected))
			}
			if n > 0 && inspected[n-1] != lines[n-1] {
				fmt.Fprintf(w.out, "Skipped finding for changed block %d, recheck the revision\n", n)
				continue
			}
			current = append(current, item)
		}
		if len(current) > 0 {
			w.Findings = current
			if err := w.recordEdits(id, source, target.Title, lines); err != nil {
				return err
			}
		}
	}
	if err := w.savePrefix(id, "reader.checkpoint", w.Checkpoint, inspected); err != nil {
		return err
	}
	if w.Next {
		fmt.Fprintf(w.out, "Saved %s through block %d\n", id, len(inspected))
	} else {
		fmt.Fprintln(w.out, "Saved", w.Checkpoint)
	}
	return nil
}

// savePrefix keeps the last display separate from explicitly confirmed coverage.
func (w *workflow) savePrefix(id, name, key string, lines []string) error {
	record := w.base(id) + key + "\n" + strings.Join(lines, "\n\n")
	if err := save(w.local(id, name), []byte(record)); err != nil {
		return fmt.Errorf("save %s: %w", name, err)
	}
	return nil
}

// readCheckpoint returns only confirmed coverage, never the latest display.
func (w *workflow) readCheckpoint(id string, source []byte, target document) ([]string, error) {
	return w.readPrefix(id, "reader.checkpoint", source, target, "")
}

// errStaleCheckpoint requires a fresh read before confirming the revised text.
var errStaleCheckpoint = errors.New("stale reader checkpoint, reconcile the source and title or reread from block 1")

// readPrefix verifies the pins, source, title and saved wording against the Through line.
func (w *workflow) readPrefix(id, name string, source []byte, target document, expected string) ([]string, error) {
	data, err := os.ReadFile(w.local(id, name))
	if err != nil {
		return nil, fmt.Errorf("load reader checkpoint %s: %w", name, err)
	}
	body, valid := strings.CutPrefix(string(data), w.base(id))
	key, text, found := strings.Cut(body, "\n")
	lines := strings.Split(text, "\n\n")
	if expected != "" && key != expected {
		return nil, fmt.Errorf("checkpoint mismatch, confirm the last range shown by next")
	}
	if !valid || !found || w.through(id, source, target, lines) != key {
		return nil, errStaleCheckpoint
	}
	return lines, nil
}

// comparePublished reuses independently reviewed text only for aligned changes
// to an original. The reader still confirms coverage and approves the new pair.
func (w *workflow) comparePublished(id string) error {
	if w.Start != 1 || w.Resume || w.Checkpoint != "" || w.Wait != 0 {
		return fmt.Errorf("--prior-work requires a separate comparison from block 1")
	}
	prior := *w
	prior.Work = w.PriorWork
	if err := prior.verifyPublished(id); err != nil {
		return fmt.Errorf("verify previous publication: %w", err)
	}
	pair := w.pair(id)
	if pair.fingerprint == "" {
		return fmt.Errorf("validate %s before comparing the revision", id)
	}
	issues, err := w.currentAssessment(id, pair)
	if err != nil {
		return err
	}
	var before, after [2]document
	for i, lang := range []string{w.From, w.To} {
		old, err := w.readPinned(id, lang)
		if err != nil {
			return fmt.Errorf("read published %s: %w", lang, err)
		}
		before[i], err = parse(old)
		if err != nil {
			return fmt.Errorf("parse published %s: %w", lang, err)
		}
		revision := pair.source
		if i == 1 {
			revision = pair.target
		}
		after[i], err = parse(revision)
		if err != nil {
			return fmt.Errorf("parse revised %s: %w", lang, err)
		}
		if before[i].Title != after[i].Title || before[i].Kind != after[i].Kind || before[i].Author != after[i].Author {
			return fmt.Errorf("changed title, kind or author requires a full reread")
		}
	}
	original, source := blocks.Split(before[0].body, -1), blocks.Split(after[0].body, -1)
	draft := blocks.Split(after[1].body, -1)
	if before[1].body != after[1].body || len(original) != len(source) || len(source) != len(draft) || !alignedPrefix(original, source) {
		return fmt.Errorf("changed translation or alignment requires a full reread")
	}
	fmt.Fprintln(w.out, "Previously approved:", id)
	for i, lang := range []string{w.From, w.To} {
		showMetadata(w.out, "Published "+lang, before[i])
		showMetadata(w.out, "Revised "+lang, after[i])
	}
	for _, issue := range issues {
		fmt.Fprintln(w.out, issue)
	}
	w.showEdits(draft, original, source, draft)
	fmt.Fprintln(w.out, w.through(id, pair.source, after[1], draft))
	return nil
}

// compare reads one draft snapshot. Only full validation can create a review record.
func (w *workflow) compare(ctx context.Context, id string) error {
	// Manual ranges neither consume nor replace the display from next.
	w.Role = ""
	if (w.Resume || w.Checkpoint != "") && w.Start != 1 {
		return fmt.Errorf("use --start only for a manual range")
	}
	if w.Checkpoint != "" && (w.Resume || w.Wait != 0) {
		return fmt.Errorf("save a checkpoint separately from waiting or resuming")
	}
	if w.Wait < 0 {
		return fmt.Errorf("wait cannot be negative")
	}
	if w.Wait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, w.Wait)
		defer cancel()
	}
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("waiting for draft range: %w", err)
		}
		ready, err := w.compareRange(id)
		if err != nil || ready {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for draft range: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// compareRange prints one snapshot, or reports an incomplete range without output.
func (w *workflow) compareRange(id string) (bool, error) {
	raw, err := w.stagedSource(id)
	if err != nil {
		return false, err
	}
	src, err := parse(raw)
	if err != nil {
		return false, fmt.Errorf("parse source: %w", err)
	}
	a := blocks.Split(src.body, -1)
	start := w.Start - 1
	if w.Wait > 0 && start >= len(a) {
		return false, fmt.Errorf("requested range starts past the source")
	}
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if w.Wait > 0 && os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read partial draft: %w", err)
	}
	dst, err := parse(draft)
	if err != nil {
		return false, fmt.Errorf("parse partial draft: %w", err)
	}
	b := blocks.Split(dst.body, -1)
	if len(b) > len(a) {
		return false, fmt.Errorf("draft exceeds source block count")
	}
	if w.Checkpoint != "" {
		return true, w.checkpoint(id, raw, dst, b)
	}
	recoverDisplay := w.Recover
	var previous, original []string
	if w.Resume {
		previous, err = w.readCheckpoint(id, raw, dst)
		if w.Next && err == errStaleCheckpoint {
			recoverDisplay = false
			previous, original = w.repairPrefix(id, raw, src, dst, b)
			if previous == nil {
				fmt.Fprintln(w.out, "Stale checkpoint, reread from block 1")
			} else {
				fmt.Fprintf(w.out, "Local repair, recheck changes through block %d and read new blocks\n", len(previous))
			}
		} else if err != nil {
			return false, err
		}
		start = len(previous)
		if start > len(b) {
			return false, fmt.Errorf("draft shorter than checkpoint, reconcile the removed blocks")
		}
	}
	changed := original != nil || previous != nil && !slices.Equal(previous, b[:start])
	if w.Wait > 0 && len(b) <= start && start < len(a) && !changed {
		return false, nil
	}
	if start > len(b) {
		return false, fmt.Errorf("start skips unavailable draft blocks")
	}
	fmt.Fprintf(w.out, "%s: %s\n%s: %s\nDraft blocks: %d/%d\n", w.From, src.Title, w.To, dst.Title, len(b), len(a))
	if recoverDisplay && w.offerDisplay(id, raw, dst, previous, b) {
		return true, nil
	}
	if changed {
		w.showEdits(previous, original, a, b)
	} else if start > 0 && !w.Next {
		fmt.Fprintln(w.out, w.through(id, raw, dst, b[:start]))
	}
	end := start + min(w.Limit, len(b)-start)
	for i := start; i < end; i++ {
		fmt.Fprintf(w.out, "[%d] %s\n    %s\n", i+1, a[i], b[i])
	}
	if end > start || changed {
		key := w.through(id, raw, dst, b[:end])
		if w.Role == "reviewer" {
			if err := w.savePrefix(id, "reader.displayed", key, b[:end]); err != nil {
				return false, err
			}
		}
		fmt.Fprintln(w.out, key)
	}
	return true, nil
}

// offerDisplay recovers an interrupted read without saving coverage. A display
// containing edits needs its entire revised prefix, including neighbors, intact.
func (w *workflow) offerDisplay(id string, source []byte, target document, confirmed, draft []string) bool {
	shown, err := w.readPrefix(id, "reader.displayed", source, target, "")
	start, end := len(confirmed), len(shown)
	if err != nil || end < start || end > len(draft) || !slices.Equal(shown[start:], draft[start:end]) {
		return false
	}
	prefixChanged := !slices.Equal(shown[:start], draft[:start])
	var edits []int
	for i, old := range confirmed {
		if old != shown[i] {
			if prefixChanged {
				return false
			}
			edits = append(edits, i+1)
		}
	}
	if len(edits) == 0 && end == start {
		return false
	}
	fmt.Fprintf(w.out, "Confirmed through %d.\n", start)
	if len(edits) > 0 {
		fmt.Fprintf(w.out, "Unconfirmed edits to blocks %s from the last display.\n", ranges(edits))
	}
	if end > start {
		fmt.Fprintf(w.out, "Unconfirmed blocks %d–%d from the last display.\n", start+1, end)
	}
	fmt.Fprintln(w.out, "Confirm only if you read the entire range and retained its findings. Otherwise replay with review --next without --recover.")
	if prefixChanged {
		fmt.Fprintln(w.out, "Earlier blocks changed. They still require review after this checkpoint.")
	}
	fmt.Fprintln(w.out, w.through(id, source, target, shown))
	return true
}

// showEdits merges adjacent context and leaves new blocks to the range printer.
func (w *workflow) showEdits(previous, original, source, draft []string) {
	if original == nil {
		original = source
	}
	next := 0
	for i, old := range previous {
		if old == draft[i] && original[i] == source[i] {
			continue
		}
		next = max(next, i-1)
		for ; next < min(i+2, len(previous)); next++ {
			if original[next] != source[next] {
				fmt.Fprintf(w.out, "Changed [%d]\n    Source before: %s\n    Source after: %s\n", next+1, original[next], source[next])
				if previous[next] != draft[next] {
					fmt.Fprintf(w.out, "    Before: %s\n    After: %s\n", previous[next], draft[next])
				} else {
					fmt.Fprintf(w.out, "    %s\n", draft[next])
				}
			} else if previous[next] != draft[next] {
				fmt.Fprintf(w.out, "Changed [%d] %s\n    Before: %s\n    After: %s\n", next+1, source[next], previous[next], draft[next])
			} else {
				fmt.Fprintf(w.out, "[%d] %s\n    %s\n", next+1, source[next], draft[next])
			}
		}
	}
}

// validate records acceptance only after the source and draft pass structural checks.
func (w *workflow) validate(id string) error {
	return w.validateSubmission(id, "")
}

// assess runs the same structural and terminology checks for manual and coordinated review.
func (w *workflow) assess(raw, draft []byte) (assessment, error) {
	src, err := parse(raw)
	if err != nil {
		return assessment{}, fmt.Errorf("parse staged source: %w", err)
	}
	dst, err := parse(draft)
	if err != nil {
		return assessment{}, fmt.Errorf("parse draft: %w", err)
	}
	if dst.Source != "" && dst.Source != src.Source {
		return assessment{}, fmt.Errorf("incorrect source URL")
	}
	if dst.OriginalSource != "" && dst.OriginalSource != src.OriginalSource {
		return assessment{}, fmt.Errorf("incorrect original source URL")
	}
	dst.Source, dst.OriginalSource = src.Source, src.OriginalSource
	dst.Kind = src.Kind
	result := assessment{src: src, dst: dst}
	if err := w.inspect(&result); err != nil {
		return assessment{}, fmt.Errorf("check translation: %w", err)
	}
	return result, nil
}

// currentAssessment checks new decisions and releases without invalidating
// the receipts used to verify a previously published edition.
func (w *workflow) currentAssessment(id string, pair validatedPair) ([]string, error) {
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return nil, fmt.Errorf("read draft for %s: %w", id, err)
	}
	result, err := w.assess(pair.source, draft)
	if err != nil {
		return nil, fmt.Errorf("revalidate %s: %w", id, err)
	}
	if !bytes.Equal(result.dst.markdown(), pair.target) {
		return nil, fmt.Errorf("revalidate %s and review its updated metadata", id)
	}
	accepted := w.findingKey(id, draft, pair.source) + strings.Join(result.issues, "\n")
	if !w.matches(id, "entry.accepted", accepted) {
		return nil, fmt.Errorf("revalidate %s against the current glossary and check the findings", id)
	}
	return result.issues, nil
}

// validateSubmission checks the same snapshot that the translator submitted.
func (w *workflow) validateSubmission(id, submission string) error {
	raw, err := w.stagedSource(id)
	if err != nil {
		return err
	}
	draft, err := os.ReadFile(w.local(id, w.To+".md"))
	if err != nil {
		return fmt.Errorf("read draft: %w", err)
	}
	result, err := w.assess(raw, draft)
	if err != nil {
		return fmt.Errorf("validate %s: %w", id, err)
	}
	dst, issues := result.dst, result.issues
	if w.Batch && !w.matches(id, "ready.md", string(dst.markdown())) {
		return fmt.Errorf("revalidate %s and review its updated metadata", id)
	}
	fmt.Fprintf(w.out, "Entry %s: %d blocks, %d words\n", id, len(blocks.Split(dst.body, -1)), len(strings.Fields(dst.body)))
	if submission != "" {
		if submission != w.findingKey(id, draft, raw) {
			return fmt.Errorf("submission changed during validation")
		}
		w.Accept = len(issues) == 0
	}
	if err := w.report(id, "entry", draft, raw, issues); err != nil {
		return fmt.Errorf("record %s findings: %w", id, err)
	}
	if w.Accept && !w.Batch {
		data := dst.markdown()
		record := w.validationRecord(id, w.base(id), draft, data, raw)
		if err := w.saveValidation(id, data, record); err != nil {
			return fmt.Errorf("stage %s: %w", id, err)
		}
	}
	return nil
}

// saveValidation stages the exact checked translation and its validation receipt.
func (w *workflow) saveValidation(id string, data []byte, record string) error {
	w.retainApprovalHistory(id)
	if err := save(w.local(id, "ready.md"), data); err != nil {
		return fmt.Errorf("save validated Markdown: %w", err)
	}
	if err := save(w.local(id, "review"), []byte(record)); err != nil {
		return fmt.Errorf("save review: %w", err)
	}
	return nil
}

// batch replays checks against the current glossary and finds repeated passages.
func (w *workflow) batch() error {
	if w.Entry != "" {
		return fmt.Errorf("use --batch separately from --entry")
	}
	seen := map[string]string{}
	count := 0
	for _, id := range w.ids {
		if w.pin(id, w.To) != "" {
			continue
		}
		pair := w.pair(id)
		raw := pair.target
		if raw == nil {
			break
		}
		fmt.Fprintln(w.out, "Checking", id)
		if err := w.validate(id); err != nil {
			return fmt.Errorf("review %s: %w", id, err)
		}
		doc, err := parse(raw)
		if err != nil {
			return fmt.Errorf("parse %s: %w", id, err)
		}
		matches := map[string][]int{}
		for i, line := range blocks.Split(doc.body, -1) {
			if len(strings.Fields(line)) < 6 && utf8.RuneCountInString(line) < 40 {
				continue
			}
			if previous := seen[line]; previous != "" && previous != id {
				matches[previous] = append(matches[previous], i+1)
			}
			seen[line] = id
		}
		var issues []string
		for prev, indices := range matches {
			if len(indices) >= 5 {
				issues = append(issues, fmt.Sprintf("Review %s blocks %s: %d matches, repeats %s", id, ranges(indices), len(indices), prev))
				continue
			}
			for _, i := range indices {
				issues = append(issues, fmt.Sprintf("Review %s block %d: repeats %s", id, i, prev))
			}
		}
		sort.Strings(issues)
		draft, err := os.ReadFile(w.local(id, w.To+".md"))
		if err != nil {
			return fmt.Errorf("read batch draft %s: %w", id, err)
		}
		if err := w.report(id, "batch", draft, pair.source, issues); err != nil {
			return fmt.Errorf("record %s batch findings: %w", id, err)
		}
		count++
	}
	if count == 0 {
		return fmt.Errorf("no consecutive validated entries to check")
	}
	key, err := w.batchKey()
	if err != nil {
		return err
	}
	if err := save(filepath.Join(w.Work, "batch.review"), []byte(key)); err != nil {
		return fmt.Errorf("record batch: %w", err)
	}
	fmt.Fprintln(w.out, "Checked:", count)
	return nil
}
