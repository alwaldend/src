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
