package translation

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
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
	if w.Checked != "" {
		id, _, ok := strings.Cut(w.Checked, ":")
		if !ok || !slices.Contains(ids, id) {
			return fmt.Errorf("sample must belong to the requested range")
		}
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
		if key != w.Checked {
			return fmt.Errorf("stale sample for %s, inspect the current approval", id)
		}
		data, err := w.excerpt(id, pair, key)
		if err != nil {
			return fmt.Errorf("verify excerpt %s: %w", id, err)
		}
		if !w.matches(id, sampleFile(key), data) {
			return fmt.Errorf("missing or changed sample for %s", id)
		}
		if err := save(w.local(id, "sample.checked"), []byte(key)); err != nil {
			return fmt.Errorf("confirm sample %s: %w", id, err)
		}
	}
	return w.waitForTask(ctx, func() (bool, error) {
		return w.nextSample(ids)
	})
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
	stamp := fmt.Sprintf("sample-v1\n%s\n%d", pair.fingerprint, info.ModTime().UnixNano())
	return pair, fmt.Sprintf("%s:%x", id, sha256.Sum256([]byte(stamp))), nil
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
		data, err := w.excerpt(id, pair, key)
		if err != nil {
			return false, fmt.Errorf("prepare sample %s: %w", id, err)
		}
		path := sampleFile(key)
		if !w.matches(id, path, data) {
			if err := save(w.local(id, path), []byte(data)); err != nil {
				return false, fmt.Errorf("retain sample %s: %w", id, err)
			}
		}
		if w.matches(id, "sample.checked", key) {
			checked++
			continue
		}
		if _, err := fmt.Fprint(w.out, data); err != nil {
			return false, fmt.Errorf("display sample %s: %w", id, err)
		}
		return true, nil
	}
	if checked == len(ids) {
		fmt.Fprintf(w.out, "Samples checked: %d/%d\n", checked, len(ids))
		return true, nil
	}
	return false, nil
}

// excerpt selects only the paired text, never reviewer notes or diagnostics.
func (w *workflow) excerpt(id string, pair validatedPair, key string) (string, error) {
	src, err := parse(pair.source)
	if err != nil {
		return "", fmt.Errorf("parse source: %w", err)
	}
	dst, err := parse(pair.target)
	if err != nil {
		return "", fmt.Errorf("parse translation: %w", err)
	}
	a, b := blocks.Split(src.body, -1), blocks.Split(dst.body, -1)
	if len(a) != len(b) {
		return "", fmt.Errorf("sample requires aligned blocks")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Entry: %s\n%s: %s\n%s: %s\n", id, w.From, src.Title, w.To, dst.Title)
	for _, i := range sampleIndices(w.Book, id, src.isAuthorNote(), len(a)) {
		fmt.Fprintf(&out, "[%d] %s\n    %s\n", i+1, a[i], b[i])
	}
	fmt.Fprintf(&out, "Sample: %s\n", key)
	return out.String(), nil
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
