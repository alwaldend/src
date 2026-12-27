package translation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"
)

// sample waits only for currently approved pairs. Feedback goes through the
// existing reviewer, so this operation cannot approve or edit a translation.
func (w *workflow) sample(ctx context.Context) error {
	ids, err := w.entryGroup()
	if err != nil {
		return fmt.Errorf("select sample range: %w", err)
	}
	if w.Wait < 0 {
		return fmt.Errorf("sample requires a nonnegative wait")
	}
	w.Role = "blind reader"
	if (w.Request != "") != (len(w.Findings) != 0) || w.Request != "" && w.Checked != "" {
		return fmt.Errorf("use --flag with numbered findings separately from --checked")
	}
	token := w.Checked
	if w.Request != "" {
		token = w.Request
	}
	if token != "" {
		id, _, ok := strings.Cut(token, ":")
		if !ok || !slices.Contains(ids, id) {
			return fmt.Errorf("sample must belong to the requested range")
		}
		if err := w.respondToSample(ctx, id, token); err != nil {
			return fmt.Errorf("record sample response: %w", err)
		}
	}
	// A partial release changes the base pins. Count only matching verified
	// samples in that prefix, and never offer already published text again.
	for len(ids) > 0 && w.pin(ids[0], w.To) != "" && !w.matches(ids[0], "base", w.base(ids[0])) {
		if err := w.checkPublishedEntry(ids[0], true); err != nil {
			return fmt.Errorf("verify prior sample: %w", err)
		}
		ids = ids[1:]
	}
	return w.waitForTask(ctx, true, func() (bool, error) {
		return w.nextSample(ids)
	})
}

// respondToSample releases the publication lock before waiting for another task.
func (w *workflow) respondToSample(ctx context.Context, id, token string) error {
	dir, err := lockBook(w.Book)
	if err != nil {
		return fmt.Errorf("protect sample: %w", err)
	}
	defer dir.Close()
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("confirm sample: %w", err)
	}
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("check pins before confirming sample: %w", err)
	}
	pair, key, err := w.samplePair(id)
	if err != nil {
		return fmt.Errorf("verify sample %s: %w", id, err)
	}
	if key == "" {
		return fmt.Errorf("stale sample for %s, inspect the current approval", id)
	}
	packet, err := w.excerpt(id, pair, key, nil)
	if err != nil {
		return fmt.Errorf("verify excerpt %s: %w", id, err)
	}
	if packet.response != token {
		return fmt.Errorf("stale sample for %s, inspect the current packet", id)
	}
	if !w.matches(id, sampleFile(key), packet.text) {
		return fmt.Errorf("missing or changed sample for %s", id)
	}
	objection, err := w.readObjection(id, key)
	if err != nil {
		return fmt.Errorf("check sample response: %w", err)
	}
	if objection.pending() {
		return fmt.Errorf("%s has a pending blind objection", id)
	}
	if w.Checked != "" {
		if err := save(w.local(id, "sample.checked"), []byte(key)); err != nil {
			return fmt.Errorf("confirm sample %s: %w", id, err)
		}
		return nil
	}
	if w.matches(id, "sample.checked", key) || objection != nil {
		return fmt.Errorf("sample for %s was already checked or resolved", id)
	}
	if w.pin(id, w.To) != "" {
		return fmt.Errorf("%s is already published, use manual review for this revision", id)
	}
	doc, err := parse(pair.source)
	if err != nil {
		return fmt.Errorf("read sample source: %w", err)
	}
	lines := blocks.Split(doc.body, -1)
	issues, err := mergeFindings(nil, w.Findings, doc.Title, lines)
	if err != nil {
		return fmt.Errorf("check sample findings: %w", err)
	}
	for _, issue := range issues {
		if issue.Block != 0 && !slices.Contains(packet.shown, issue.Block-1) {
			return fmt.Errorf("block %d outside the sample for %s", issue.Block, id)
		}
	}
	flag := blindObjection{Token: key, Base: digest([]byte(w.base(id))), Findings: w.Findings, Raised: time.Now().UTC()}
	if err := w.saveObjection(id, flag); err != nil {
		return fmt.Errorf("queue findings: %w", err)
	}
	fmt.Fprintln(w.out, "Flagged", id)
	return nil
}

// currentExcerpt verifies retained evidence without recreating a missing packet.
func (w *workflow) currentExcerpt(id string, pair validatedPair, key string) (bool, error) {
	data, err := w.excerpt(id, pair, key, nil)
	if err != nil {
		return false, fmt.Errorf("reconstruct sample: %w", err)
	}
	return w.matches(id, sampleFile(key), data.text), nil
}

// samplePair binds each confirmation to the validated pair and this particular
// approval. Even reapproval of identical wording retires the previous check.
func (w *workflow) samplePair(id string) (validatedPair, string, error) {
	info, err := os.Stat(w.local(id, "bilingual.review"))
	if os.IsNotExist(err) {
		return validatedPair{}, "", nil
	}
	if err != nil {
		return validatedPair{}, "", fmt.Errorf("locate approval: %w", err)
	}
	pair := w.pair(id)
	if !w.approved(id, pair) {
		return validatedPair{}, "", nil
	}
	if _, stale := w.pending(id); stale {
		return validatedPair{}, "", fmt.Errorf("missing current validation for %s", id)
	}
	return pair, sampleKey(id, pair, info), nil
}

// sampleKey changes even when identical wording receives a new approval.
func sampleKey(id string, pair validatedPair, info os.FileInfo) string {
	stamp := fmt.Sprintf("sample-v1\n%s\n%d", pair.fingerprint, info.ModTime().UnixNano())
	return fmt.Sprintf("%s:%x", id, sha256.Sum256([]byte(stamp)))
}

// sampleFile names a retained packet using only a locally generated key.
func sampleFile(key string) string {
	_, revision, _ := strings.Cut(key, ":")
	return "samples/" + revision + ".md"
}

// nextSample skips pending entries so that a late revision never holds up
// independent reading of another approved pair.
func (w *workflow) nextSample(ids []string) (bool, error) {
	checked := 0
	for _, id := range ids {
		pair, key, err := w.samplePair(id)
		if err != nil {
			return false, fmt.Errorf("check approval %s: %w", id, err)
		}
		if key == "" {
			continue
		}
		flag, err := w.readObjection(id, key)
		if err != nil {
			return false, fmt.Errorf("inspect sample %s: %w", id, err)
		}
		if flag.pending() {
			continue
		}
		var display *strings.Builder
		if !w.matches(id, "sample.checked", key) {
			display = new(strings.Builder)
		}
		packet, err := w.excerpt(id, pair, key, display)
		if err != nil {
			return false, fmt.Errorf("prepare sample %s: %w", id, err)
		}
		if packet.record != nil || !w.matches(id, sampleFile(key), packet.text) {
			if err := w.retainSample(id, key, packet); err != nil {
				return false, fmt.Errorf("retain sample %s: %w", id, err)
			}
			// Recovery can retire a confirmation if the packet expanded.
			if display == nil && !w.matches(id, "sample.checked", key) {
				display = new(strings.Builder)
				if _, err := w.excerpt(id, pair, key, display); err != nil {
					return false, fmt.Errorf("display recovered sample %s: %w", id, err)
				}
			}
		}
		if display == nil {
			checked++
			continue
		}
		if _, err := fmt.Fprint(w.out, display.String()); err != nil {
			return false, fmt.Errorf("display sample %s: %w", id, err)
		}
		return true, nil
	}
	if checked == len(ids) {
		fmt.Fprintf(w.out, "Samples checked: %d/%d\n", w.Limit, w.Limit)
		return true, nil
	}
	return false, nil
}

// samplePacket keeps objections and release checks tied to the same selection.
type samplePacket struct {
	// text holds the retained excerpt without source-only context.
	text string
	// response binds blind confirmations and findings to the offered selection.
	response string
	// shown lists the paired paragraphs that can receive findings.
	shown []int
	// record holds the next comparison baseline only when it needs saving.
	record []byte
}

// retainSample serializes baseline changes and recovery with approval and release.
func (w *workflow) retainSample(id, key string, packet samplePacket) error {
	dir, err := lockBook(w.Book)
	if err != nil {
		return fmt.Errorf("protect sample coverage: %w", err)
	}
	defer dir.Close()
	if err := w.checkPins(); err != nil {
		return fmt.Errorf("check pins before retaining sample: %w", err)
	}
	_, current, err := w.samplePair(id)
	if err != nil {
		return fmt.Errorf("recheck approval: %w", err)
	}
	if current != key {
		return fmt.Errorf("stale sample, inspect the current approval")
	}
	path := sampleFile(key)
	retained := w.matches(id, path, packet.text)
	if packet.record != nil {
		// If the original selection cannot be recovered, require another
		// explicit check before replacing the retained evidence.
		if !retained && w.matches(id, "sample.checked", key) {
			if err := os.Remove(w.local(id, "sample.checked")); err != nil {
				return fmt.Errorf("retire incomplete check: %w", err)
			}
		}
		if err := save(w.local(id, "sample.blocks"), packet.record); err != nil {
			return fmt.Errorf("save sample coverage: %w", err)
		}
	}
	if !retained {
		if err := save(w.local(id, path), []byte(packet.text)); err != nil {
			return fmt.Errorf("save excerpt: %w", err)
		}
	}
	return nil
}

// sampleCoverage tracks the last displayed approval without copying unsampled prose.
type sampleCoverage struct {
	// Token identifies the displayed approval.
	Token string `json:"sample"`
	// Base binds comparisons to the same book, language pair and pins.
	Base string `json:"base"`
	// Pairs stores a digest of each aligned source and target paragraph.
	Pairs []string `json:"pairs"`
	// Additional marks displayed paragraphs outside the benchmark.
	Additional []bool `json:"additional"`
	// Pending preserves unchecked edits even within a temporary benchmark.
	Pending []bool `json:"pending,omitempty"`
	// Recovered requires a separate response for an expanded recovery packet.
	Recovered bool `json:"recovered,omitempty"`
}

// previousSample distinguishes a first sample from legacy or incomplete evidence.
func (w *workflow) previousSample(id, key string) (sampleCoverage, bool, error) {
	data, err := os.ReadFile(w.local(id, "sample.blocks"))
	if err == nil {
		var prior sampleCoverage
		sum, record, ok := bytes.Cut(data, []byte("\n"))
		if ok && digest(record) == string(sum) && json.Unmarshal(record, &prior) == nil &&
			prior.Base == digest([]byte(w.base(id))) && len(prior.Pairs) == len(prior.Additional) &&
			(prior.Pending == nil || len(prior.Pending) == len(prior.Pairs)) {
			if prior.Pending == nil {
				prior.Pending = prior.Additional
			}
			return prior, true, nil
		}
		return sampleCoverage{}, true, nil
	}
	if !os.IsNotExist(err) {
		return sampleCoverage{}, false, fmt.Errorf("read prior sample: %w", err)
	}
	// Older readers retained only the excerpt. An exact first check can
	// still be verified, but a prior approval needs a full comparison.
	checked, err := os.ReadFile(w.local(id, "sample.checked"))
	if err == nil {
		if string(checked) != key {
			return sampleCoverage{}, true, nil
		}
		// checkPublishedEntry verifies both new pins before replaying the
		// previous base. Only that prefix may use its exact legacy packet
		// after multiple approvals: published text cannot be sampled again.
		var published workflow
		if err := json.Unmarshal(w.original, &published.pins); err != nil {
			return sampleCoverage{}, false, fmt.Errorf("check published sample pins: %w", err)
		}
		pin := published.pin(id, w.To)
		if pin != "" && (pin != w.pin(id, w.To) || published.pin(id, w.From) != w.pin(id, w.From)) {
			return sampleCoverage{}, false, nil
		}
	} else if !os.IsNotExist(err) {
		return sampleCoverage{}, false, fmt.Errorf("read prior check: %w", err)
	}
	files, err := os.ReadDir(w.local(id, "samples"))
	if err != nil && !os.IsNotExist(err) {
		return sampleCoverage{}, false, fmt.Errorf("list prior samples: %w", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".md") && "samples/"+file.Name() != sampleFile(key) {
			return sampleCoverage{}, true, nil
		}
	}
	return sampleCoverage{}, false, nil
}

// selectSample adds changed pairs once, retaining unconfirmed additions across
// approvals. A missing comparison or changed alignment requires every pair.
func (w *workflow) selectSample(id, key string, a, b []string, benchmark []int) (samplePacket, error) {
	prior, repeat, err := w.previousSample(id, key)
	if err != nil {
		return samplePacket{}, fmt.Errorf("check previous coverage: %w", err)
	}
	var packet samplePacket
	if prior.Token != key || len(prior.Pairs) != len(a) {
		next := sampleCoverage{
			Token: key, Base: digest([]byte(w.base(id))),
			Pairs: make([]string, len(a)), Pending: make([]bool, len(a)),
			Recovered: repeat && prior.Token == "",
		}
		checked := prior.Token != "" && w.matches(id, "sample.checked", prior.Token)
		for i := range a {
			next.Pairs[i] = digest([]byte(fmt.Sprintf("%d:%s%s", len(a[i]), a[i], b[i])))
			next.Pending[i] = repeat && (len(prior.Pairs) != len(a) ||
				prior.Pairs[i] != next.Pairs[i] || !checked && prior.Pending[i])
		}
		next.Additional = slices.Clone(next.Pending)
		for _, i := range benchmark {
			next.Additional[i] = false
		}
		data, err := json.Marshal(next)
		if err != nil {
			return samplePacket{}, fmt.Errorf("encode sample coverage: %w", err)
		}
		packet.record = append([]byte(digest(data)+"\n"), data...)
		prior = next
	}
	packet.shown = benchmark
	for i, additional := range prior.Additional {
		if additional {
			packet.shown = append(packet.shown, i)
		}
	}
	slices.Sort(packet.shown)
	packet.response = key
	if prior.Recovered && len(packet.shown) > len(benchmark) {
		// Approval keys still own receipts and objections. An earlier token
		// for this same approval must not confirm newly exposed paragraphs.
		scope := fmt.Sprintf("sample-recovery-v1\n%s\n%v", key, packet.shown)
		packet.response = fmt.Sprintf("%s:%x", id, sha256.Sum256([]byte(scope)))
	}
	return packet, nil
}

// excerpt returns the retained packet. Only the blind reader's display adds
// source context. Reviewers resolving findings get paired neighbors as before.
func (w *workflow) excerpt(id string, pair validatedPair, key string, display *strings.Builder, findings ...string) (samplePacket, error) {
	src, err := parse(pair.source)
	if err != nil {
		return samplePacket{}, fmt.Errorf("parse source: %w", err)
	}
	dst, err := parse(pair.target)
	if err != nil {
		return samplePacket{}, fmt.Errorf("parse translation: %w", err)
	}
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(a) != len(b) {
		return samplePacket{}, fmt.Errorf("sample requires aligned blocks")
	}
	var result samplePacket
	var packet strings.Builder
	var out io.Writer = &packet
	if display != nil {
		out = io.MultiWriter(&packet, display)
	}
	fmt.Fprintf(out, "Entry: %s\n%s: %s\n%s: %s\n", id, w.From, src.Title, w.To, dst.Title)
	label := "Sample"
	if len(findings) == 0 {
		benchmark := sampleIndices(w.Book, id, src.isAuthorNote(), len(a))
		result, err = w.selectSample(id, key, a, b, benchmark)
		if err != nil {
			return samplePacket{}, fmt.Errorf("select sample: %w", err)
		}
		for n, i := range result.shown {
			if display != nil && n > 0 {
				// Show only the edges of each gap, once for a shared neighbor.
				first, last := result.shown[n-1]+1, i-1
				if first <= last {
					fmt.Fprintf(display, "Source %d: %s\n", first+1, a[first])
				}
				if first < last {
					fmt.Fprintf(display, "Source %d: %s\n", last+1, a[last])
				}
			}
			fmt.Fprintf(out, "[%d] %s\n    %s\n", i+1, a[i], b[i])
		}
		if extra := len(result.shown) - len(benchmark); extra > 0 {
			fmt.Fprintf(out, "Benchmark pairs: %d\nAdditional pairs: %d\n", len(benchmark), extra)
		}
		key = result.response
	} else {
		label = "Objection"
		issues, err := mergeFindings(nil, findings, dst.Title, b)
		if err != nil {
			return samplePacket{}, fmt.Errorf("read numbered findings: %w", err)
		}
		show := make([]bool, len(a))
		for _, issue := range issues {
			fmt.Fprintln(out, "Blind finding:", issue.Finding)
			for i := max(0, issue.Block-2); i < min(len(a), issue.Block+1); i++ {
				show[i] = true
			}
		}
		for i, visible := range show {
			if visible {
				fmt.Fprintf(out, "[%d] %s\n    %s\n", i+1, a[i], b[i])
			}
		}
	}
	fmt.Fprintf(out, "%s: %s\n", label, key)
	result.text = packet.String()
	return result, nil
}

// sampleIndices uses only the book, entry and original structure. The stable
// choice of four distinct interior blocks survives translation edits.
func sampleIndices(book, id string, note bool, count int) []int {
	if note || count <= 6 {
		all := make([]int, count)
		for i := range all {
			all[i] = i
		}
		return all
	}
	seed := sha256.Sum256([]byte(book + "\n" + id))
	rng := rand.New(rand.NewPCG(binary.LittleEndian.Uint64(seed[:8]), binary.LittleEndian.Uint64(seed[8:16])))
	selected := []int{0, count - 1}
	for _, i := range rng.Perm(count - 2)[:4] {
		selected = append(selected, i+1)
	}
	slices.Sort(selected)
	return selected
}

// blindObjection preserves one blind reader's report and the independent response.
type blindObjection struct {
	// Token identifies the displayed approval, including its timestamp.
	Token string `json:"sample"`
	// Base scopes historical timings to the selected translation.
	Base string `json:"base"`
	// Findings contains numbered problems for the bilingual reviewer.
	Findings []string `json:"findings"`
	// Raised starts the handoff clock.
	Raised time.Time `json:"raised"`
	// Decision distinguishes withdrawal from a dismissal.
	Decision string `json:"decision,omitempty"`
	// Resolved measures when the reviewer acted on the report.
	Resolved time.Time `json:"resolved"`
}

// pending excludes absent and explicitly resolved objections.
func (f *blindObjection) pending() bool { return f != nil && f.Decision == "" }

// showObjection supplies the reviewer with the current paired text and decision token.
func (w *workflow) showObjection(id string, pair validatedPair, f *blindObjection) error {
	data, err := w.excerpt(id, pair, f.Token, nil, f.Findings...)
	if err != nil {
		return fmt.Errorf("prepare blind findings: %w", err)
	}
	if _, err := fmt.Fprint(w.out, data.text); err != nil {
		return fmt.Errorf("display blind findings: %w", err)
	}
	return nil
}

// saveObjection only receives locally derived tokens.
func (w *workflow) saveObjection(id string, f blindObjection) error {
	data, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("encode blind objection: %w", err)
	}
	if err := save(w.local(id, sampleFile(f.Token)+".json"), data); err != nil {
		return fmt.Errorf("record blind objection: %w", err)
	}
	return nil
}

// readObjection refuses to treat a damaged report as permission to publish.
func (w *workflow) readObjection(id, key string) (*blindObjection, error) {
	data, err := os.ReadFile(w.local(id, sampleFile(key)+".json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read blind objection: %w", err)
	}
	var f blindObjection
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode blind objection: %w", err)
	}
	if f.Token != key || f.Base != digest([]byte(w.base(id))) || len(f.Findings) == 0 || f.Raised.IsZero() ||
		(f.Decision == "") != f.Resolved.IsZero() || f.Decision != "" && f.Decision != "dismissed" {
		return nil, fmt.Errorf("invalid blind objection for %s", id)
	}
	return &f, nil
}

// currentSample checks an already verified pair without reloading chapter text.
func (w *workflow) currentSample(id string, pair validatedPair) (string, *blindObjection, error) {
	info, err := os.Stat(w.local(id, "bilingual.review"))
	if err != nil {
		return "", nil, fmt.Errorf("locate current approval: %w", err)
	}
	key := sampleKey(id, pair, info)
	flag, err := w.readObjection(id, key)
	if err != nil {
		return "", nil, fmt.Errorf("check sample %s: %w", id, err)
	}
	return key, flag, nil
}

// currentObjection checks for feedback on this approval.
func (w *workflow) currentObjection(id string, pair validatedPair) (*blindObjection, error) {
	_, flag, err := w.currentSample(id, pair)
	if err != nil {
		return nil, fmt.Errorf("check current objection: %w", err)
	}
	return flag, nil
}

// finishBatch checks outstanding feedback only after every approval has a
// matching sample. Idle polls need no additional reads of chapter text.
func (w *workflow) finishBatch() (bool, error) {
	for _, id := range w.ids {
		if w.pin(id, w.To) != "" {
			continue
		}
		if n, stale := w.pending(id); n != 0 || stale {
			return false, nil
		}
		pair := w.pair(id)
		if !w.approved(id, pair) {
			return false, nil
		}
		key, flag, err := w.currentSample(id, pair)
		if err != nil {
			return false, fmt.Errorf("check batch sample for %s: %w", id, err)
		}
		if flag.pending() || !w.matches(id, "sample.checked", key) {
			return false, nil
		}
		current, err := w.currentExcerpt(id, pair, key)
		if err != nil {
			return false, fmt.Errorf("verify excerpt %s: %w", id, err)
		}
		if !current {
			return false, nil
		}
		if _, open, err := w.corrections(id, pair.source, pair.target); err != nil {
			return false, fmt.Errorf("check corrections for %s: %w", id, err)
		} else if open {
			return false, nil
		}
	}
	if err := w.checkPins(); err != nil {
		return false, fmt.Errorf("check batch pins: %w", err)
	}
	fmt.Fprintln(w.out, "Batch complete through", w.ThroughEntry)
	return true, nil
}

// checkSampleRelease blocks unresolved objections even outside a benchmark.
func (w *workflow) checkSampleRelease(id string) error {
	pair, key, err := w.samplePair(id)
	if err != nil {
		return fmt.Errorf("check sample approval %s: %w", id, err)
	}
	if key == "" {
		return fmt.Errorf("%s needs independent bilingual review", id)
	}
	f, err := w.readObjection(id, key)
	if err != nil {
		return fmt.Errorf("check blind objection %s: %w", id, err)
	}
	if f.pending() {
		return fmt.Errorf("%s has a pending blind objection", id)
	}
	if w.RequireSamples {
		current, err := w.currentExcerpt(id, pair, key)
		if err != nil {
			return fmt.Errorf("verify blind check %s: %w", id, err)
		}
		if !current || !w.matches(id, "sample.checked", key) {
			return fmt.Errorf("%s needs a current blind check", id)
		}
	}
	return nil
}

// resolveObjection requires an explicit reviewer decision on this exact sample.
func (w *workflow) resolveObjection(id string, pair validatedPair, f *blindObjection) error {
	switch {
	case w.Dismiss == f.Token:
		f.Decision = "dismissed"
	case w.Reopen && w.Request == f.Token:
		w.Request = pair.fingerprint
		if err := w.requestEdits(id, pair); err != nil {
			return fmt.Errorf("reopen flagged pair: %w", err)
		}
		f.Decision = "reopened"
	case w.Dismiss != "" || w.Request != "":
		return fmt.Errorf("stale objection for %s, use the displayed Objection token", id)
	case w.Approve != "" || w.FullRead || len(w.Findings) != 0:
		return fmt.Errorf("%s has a pending blind objection", id)
	default:
		return w.showObjection(id, pair, f)
	}
	f.Resolved = time.Now().UTC()
	if err := w.saveObjection(id, *f); err != nil {
		return fmt.Errorf("record reviewer decision: %w", err)
	}
	if f.Decision == "dismissed" {
		fmt.Fprintln(w.out, "Dismissed blind objection for", id)
	}
	return nil
}
