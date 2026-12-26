package translation

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// draftChunk measures one accepted append, independently of concurrent work.
type draftChunk struct {
	// First is the first translated source block, numbered from one.
	First int `json:"first"`
	// Last is the final block supplied in this append.
	Last int `json:"last"`
	// Words counts whitespace-separated tokens in the new Markdown body.
	Words int `json:"words"`
	// Elapsed spans range delivery through input receipt. Zero means unavailable.
	Elapsed time.Duration `json:"elapsed_ns"`
}

// startDrafting timestamps the latest display of the exact source and draft position.
func (w *workflow) startDrafting(id, at string) {
	record := at + "\n" + time.Now().UTC().Format(time.RFC3339Nano)
	if err := save(w.local(id, "drafting.start"), []byte(record)); err != nil {
		fmt.Fprintln(w.out, "Drafting start unavailable:", err)
	}
}

// draftChunks ignores missing, damaged or superseded local timing data.
func (w *workflow) draftChunks(id string, frozen []byte) []draftChunk {
	data, err := os.ReadFile(w.local(id, "drafting"))
	if err != nil {
		return nil
	}
	body, ok := bytes.CutPrefix(data, []byte(digest(frozen)+"\n"))
	var chunks []draftChunk
	if !ok || json.Unmarshal(body, &chunks) != nil {
		return nil
	}
	return chunks
}

// recordDrafting keeps timing optional so an unmeasured append remains recoverable.
func (w *workflow) recordDrafting(u update, received time.Time) {
	if data, err := os.ReadFile(w.local(u.id, "drafting.start")); err == nil {
		at, stamp, _ := strings.Cut(string(data), "\n")
		start, err := time.Parse(time.RFC3339Nano, stamp)
		if at == w.At && err == nil && !start.IsZero() && received.After(start) {
			u.chunk.Elapsed = received.Sub(start)
		}
	}
	frozen := []byte(w.sourceRecord(u.id, u.raw))
	chunks := w.draftChunks(u.id, frozen)
	for len(chunks) > 0 && chunks[len(chunks)-1].Last >= u.chunk.First {
		chunks = chunks[:len(chunks)-1]
	}
	data, err := json.Marshal(append(chunks, u.chunk))
	if err == nil {
		err = save(w.local(u.id, "drafting"), append([]byte(digest(frozen)+"\n"), data...))
	}
	if err != nil {
		fmt.Fprintln(w.out, "Drafting timing unavailable:", err)
	}
}

// showDrafting keeps observed drafting speeds separate from the batch window.
func (w *workflow) showDrafting(id string) {
	frozen, err := os.ReadFile(w.local(id, "frozen"))
	chunks := w.draftChunks(id, frozen)
	if err != nil || len(chunks) == 0 {
		fmt.Fprintln(w.out, id, "drafting unavailable")
		return
	}
	for _, c := range chunks {
		fmt.Fprintf(w.out, "%s drafting blocks=%d-%d words=%d", id, c.First, c.Last, c.Words)
		if c.Elapsed <= 0 {
			fmt.Fprintln(w.out, " elapsed=unavailable wpm=unavailable")
			continue
		}
		elapsed := c.Elapsed
		if elapsed >= time.Millisecond {
			elapsed = elapsed.Round(time.Millisecond)
		}
		fmt.Fprintf(w.out, " elapsed=%s wpm=%.1f\n", elapsed, float64(c.Words)/c.Elapsed.Minutes())
	}
}

// counters mirrors cumulative Codex usage. Cached input is a subset of input.
type counters struct {
	// Input includes cached tokens.
	Input int64 `json:"input_tokens"`
	// Cached counts input served from cache.
	Cached int64 `json:"cached_input_tokens"`
	// Output includes reasoning tokens.
	Output int64 `json:"output_tokens"`
}

// usage reads only counters from a caller-selected session with a known baseline.
func usage(path string, start, end time.Time) (counters, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return counters{}, false, fmt.Errorf("open role session: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 32<<20)
	var baseline, last counters
	var before, inside bool
	for scanner.Scan() {
		if !bytes.Contains(scanner.Bytes(), []byte(`"total_token_usage"`)) {
			continue
		}
		var row struct {
			Timestamp time.Time `json:"timestamp"`
			Type      string    `json:"type"`
			Payload   struct {
				Type string `json:"type"`
				Info struct {
					Total *counters `json:"total_token_usage"`
				} `json:"info"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return counters{}, false, fmt.Errorf("decode usage: %w", err)
		}
		total := row.Payload.Info.Total
		if row.Type != "event_msg" || row.Payload.Type != "token_count" || total == nil || row.Timestamp.After(end) {
			continue
		}
		if row.Timestamp.Before(start) {
			baseline = *total
			before = true
			continue
		}
		if !before {
			return counters{}, false, nil
		}
		if !inside {
			last = baseline
		}
		if total.Input < last.Input || total.Cached < last.Cached || total.Output < last.Output {
			return counters{}, false, fmt.Errorf("session counters reset during batch")
		}
		last = *total
		inside = true
	}
	if err := scanner.Err(); err != nil {
		return counters{}, false, fmt.Errorf("scan session: %w", err)
	}
	return counters{Input: last.Input - baseline.Input, Cached: last.Cached - baseline.Cached, Output: last.Output - baseline.Output}, inside, nil
}

// stats reports observed file times without treating concurrent stages as active agent time.
func (w *workflow) stats() error {
	if w.Entry == "" || w.Limit < 1 {
		return fmt.Errorf("stats requires --entry and positive --limit")
	}
	var start, end time.Time
	remaining := w.Limit
	for _, id := range w.ids {
		if id < w.Entry {
			continue
		}
		if remaining == 0 {
			break
		}
		remaining--
		fmt.Fprintf(w.out, "%s", id)
		stamps := map[string]time.Time{}
		for _, stage := range []string{"frozen", "chunk", "first.submission", "submission", "reader.checkpoint", "review", "bilingual.review"} {
			info, err := os.Stat(w.local(id, stage))
			if os.IsNotExist(err) {
				fmt.Fprintf(w.out, " %s=unavailable", stage)
				continue
			}
			if err != nil {
				return fmt.Errorf("read stage time: %w", err)
			}
			stamp := info.ModTime()
			stamps[stage] = stamp
			if start.IsZero() || stamp.Before(start) {
				start = stamp
			}
			if stamp.After(end) {
				end = stamp
			}
			fmt.Fprintf(w.out, " %s=%s", stage, stamp.UTC().Format(time.RFC3339))
		}
		for _, delta := range [][3]string{{"prepare_to_submit", "frozen", "first.submission"}, {"last_submit_to_validation", "submission", "review"}, {"submit_to_approval", "first.submission", "bilingual.review"}} {
			a, b := stamps[delta[1]], stamps[delta[2]]
			if !a.IsZero() && !b.Before(a) {
				fmt.Fprintf(w.out, " %s=%s", delta[0], b.Sub(a).Round(time.Second))
			}
		}
		fmt.Fprintln(w.out)
		w.showDrafting(id)
	}
	if start.IsZero() {
		return fmt.Errorf("no local timing data")
	}
	fmt.Fprintln(w.out, "Observed span:", end.Sub(start).Round(time.Second))
	if len(w.Sessions) == 0 {
		fmt.Fprintln(w.out, "Tokens unavailable (supply --session role=path)")
	}
	for _, arg := range w.Sessions {
		role, path, ok := strings.Cut(arg, "=")
		if !ok || !component.MatchString(role) || path == "" {
			return fmt.Errorf("expected --session role=path")
		}
		c, ok, err := usage(path, start, end)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(w.out, role, "tokens unavailable")
			continue
		}
		fmt.Fprintf(w.out, "%s input=%d cached=%d uncached=%d output=%d total=%d\n", role, c.Input, c.Cached, c.Input-c.Cached, c.Output, c.Input+c.Output)
	}
	return nil
}
