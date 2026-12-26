package translation

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
)

// counters mirrors Codex token usage. Cached input is a subset of input.
type counters struct {
	// Input includes cached tokens.
	Input int64 `json:"input_tokens"`
	// Cached counts input served from cache.
	Cached int64 `json:"cached_input_tokens"`
	// Output includes reasoning tokens.
	Output int64 `json:"output_tokens"`
}

// decodeCounters requires all three fields, even when their value is zero.
func decodeCounters(data json.RawMessage) (counters, error) {
	c := counters{Input: -1, Cached: -1, Output: -1}
	if err := json.Unmarshal(data, &c); err != nil {
		return counters{}, fmt.Errorf("decode counters: %w", err)
	}
	if c.Input < c.Cached || c.Cached < 0 || c.Output < 0 || c.Input > math.MaxInt64-c.Output {
		return counters{}, fmt.Errorf("invalid token counters")
	}
	return c, nil
}

// requestUsage identifies one local response across the supplied rollouts.
type requestUsage struct {
	// thread owns the response, even if a different session inherited it.
	thread string
	// tokens detects inconsistent copies without retaining message content.
	tokens counters
	// selected records whether the original response fell within the window.
	selected bool
}

// sessionUsage reports request costs or a legacy cumulative delta.
type sessionUsage struct {
	// thread identifies the local session for attribution and duplicate checks.
	thread string
	// tokens contains the selected input and output counts.
	tokens counters
	// available distinguishes a measured zero from missing data.
	available bool
	// records prevents cumulative fallback even for an empty selection.
	records bool
	// requests counts distinct local responses in the window.
	requests int
	// compactions counts selected responses identified by compaction receipts.
	compactions int
	// completions counts distinct local compaction items completed in the window.
	completions int
	// timed counts completions with both endpoints in the window.
	timed int
	// compactionElapsed sums only measured intervals, independent of token costs.
	compactionElapsed time.Duration
}

// requestRecord selects just the session, response and compaction fields.
type requestRecord struct {
	// Timestamp places a response inside or outside the selected window.
	Timestamp time.Time `json:"timestamp"`
	// Type distinguishes direct records from embedded copies.
	Type string `json:"type"`
	// Payload retains only the metadata needed to attribute costs.
	Payload struct {
		// ID identifies the session in the first metadata record.
		ID string `json:"id"`
		// Inherited is the last ordinal copied from the parent.
		Inherited int `json:"subagent_history_start_ordinal"`
		// Thread identifies the request's original session.
		Thread string `json:"thread_id"`
		// Response uniquely identifies a provider response.
		Response string `json:"response_id"`
		// Usage holds this response's counts, including cached input.
		Usage json.RawMessage `json:"usage"`
		// Compaction links a summary to an already metered response.
		Compaction string `json:"compaction_response_id"`
		// Type distinguishes item completions from other events.
		Type string `json:"type"`
		// Item identifies the operation independently of its provider response.
		Item struct {
			// Type identifies context compactions.
			Type string `json:"type"`
			// ID identifies repeated copies of one item in this thread.
			ID string `json:"id"`
		} `json:"item"`
		// StartedAtMS is the optional start time in Unix milliseconds.
		StartedAtMS *int64 `json:"started_at_ms"`
		// CompletedAtMS is the optional completion time in Unix milliseconds.
		CompletedAtMS *int64 `json:"completed_at_ms"`
	} `json:"payload"`
}

// countCompaction uses item times for elapsed work. The log timestamp can
// locate an untimed completion, but cannot supply a missing endpoint.
func (u *sessionUsage) countCompaction(row requestRecord, start, end time.Time, seen map[string]bool) {
	p := row.Payload
	if p.Type != "item_completed" || p.Item.Type != "ContextCompaction" ||
		u.thread == "" || p.Thread != u.thread || p.Item.ID == "" || seen[p.Item.ID] {
		return
	}
	seen[p.Item.ID] = true
	completed := row.Timestamp
	if p.CompletedAtMS != nil {
		completed = time.UnixMilli(*p.CompletedAtMS)
	}
	if completed.Before(start) || completed.After(end) {
		return
	}
	u.completions++
	if p.StartedAtMS == nil || p.CompletedAtMS == nil {
		return
	}
	started := time.UnixMilli(*p.StartedAtMS)
	if started.Before(start) || started.After(completed) {
		return
	}
	elapsed := completed.Sub(started)
	if elapsed >= math.MaxInt64-u.compactionElapsed {
		return
	}
	u.compactionElapsed += elapsed
	u.timed++
}

// countRequest deduplicates before applying the window. A copy with a later
// timestamp cannot bring an earlier response into the selection.
func (u *sessionUsage) countRequest(row requestRecord, selected bool, seen map[string]requestUsage) error {
	p := row.Payload
	if u.thread == "" || p.Thread == "" {
		return fmt.Errorf("missing request session or thread")
	}
	if p.Thread != u.thread {
		return nil
	}
	u.records = true
	if p.Response == "" || row.Timestamp.IsZero() {
		return fmt.Errorf("missing request response ID or timestamp")
	}
	c, err := decodeCounters(p.Usage)
	if err != nil {
		return fmt.Errorf("read request: %w", err)
	}
	if prior, ok := seen[p.Response]; ok {
		if prior.thread != u.thread || prior.tokens != c {
			return fmt.Errorf("conflicting request counts or thread")
		}
		return nil
	}
	seen[p.Response] = requestUsage{thread: u.thread, tokens: c, selected: selected}
	if !selected {
		return nil
	}
	if c.Input+c.Output > math.MaxInt64-u.tokens.Input-u.tokens.Output {
		return fmt.Errorf("request token total overflow")
	}
	u.tokens.Input += c.Input
	u.tokens.Cached += c.Cached
	u.tokens.Output += c.Output
	u.requests++
	return nil
}

// usage counts local requests first. A legacy log alone needs a second pass,
// so cumulative resets and missing baselines can never hide request records.
func usage(path string, start, end time.Time, seen map[string]requestUsage) (sessionUsage, error) {
	file, err := os.Open(path)
	if err != nil {
		return sessionUsage{}, fmt.Errorf("open role session: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 32<<20)
	var result sessionUsage
	var inherited int
	compacted := make(map[string]bool)
	completions := make(map[string]bool)
	for ordinal := 0; scanner.Scan(); ordinal++ {
		line := scanner.Bytes()
		if ordinal > 0 {
			if ordinal <= inherited {
				continue
			}
			if !bytes.Contains(line, []byte(`"token_usage_record"`)) &&
				!bytes.Contains(line, []byte(`"compaction_response_id"`)) &&
				!bytes.Contains(line, []byte(`"ContextCompaction"`)) {
				continue
			}
		}
		var row requestRecord
		if err := json.Unmarshal(line, &row); err != nil {
			return sessionUsage{}, fmt.Errorf("decode session record %d: %w", ordinal, err)
		}
		p := row.Payload
		switch row.Type {
		case "session_meta":
			if ordinal == 0 {
				result.thread, inherited = p.ID, p.Inherited
				if result.thread == "" || inherited < 0 {
					return sessionUsage{}, fmt.Errorf("invalid request session metadata")
				}
			}
		case "compacted":
			if p.Compaction != "" {
				compacted[p.Compaction] = true
			}
		case "event_msg":
			result.countCompaction(row, start, end, completions)
		case "token_usage_record":
			selected := !row.Timestamp.Before(start) && !row.Timestamp.After(end)
			if err := result.countRequest(row, selected, seen); err != nil {
				return sessionUsage{}, fmt.Errorf("session record %d: %w", ordinal, err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return sessionUsage{}, fmt.Errorf("scan session: %w", err)
	}
	if result.records {
		for id := range compacted {
			if r := seen[id]; r.selected && r.thread == result.thread {
				result.compactions++
			}
		}
		result.available = result.requests > 0
		return result, nil
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return sessionUsage{}, fmt.Errorf("rewind legacy session: %w", err)
	}
	result.tokens, result.available, err = legacyUsage(file, inherited, start, end)
	if err != nil {
		return sessionUsage{}, fmt.Errorf("legacy session: %w", err)
	}
	return result, nil
}

// legacyUsage requires a pre-window baseline and a later cumulative reading.
func legacyUsage(file *os.File, inherited int, start, end time.Time) (counters, bool, error) {
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 32<<20)
	var baseline, last counters
	var before, inside bool
	for ordinal := 0; scanner.Scan(); ordinal++ {
		if ordinal > 0 && ordinal <= inherited || !bytes.Contains(scanner.Bytes(), []byte(`"total_token_usage"`)) {
			continue
		}
		var row struct {
			// Timestamp locates the cumulative reading relative to the window.
			Timestamp time.Time `json:"timestamp"`
			// Type restricts readings to top-level events.
			Type string `json:"type"`
			// Payload holds the token counter event.
			Payload struct {
				// Type identifies token count events.
				Type string `json:"type"`
				// Info may be missing on events without a measurement.
				Info struct {
					// Total is the cumulative session usage.
					Total *json.RawMessage `json:"total_token_usage"`
				} `json:"info"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return counters{}, false, fmt.Errorf("decode usage: %w", err)
		}
		raw := row.Payload.Info.Total
		if row.Type != "event_msg" || row.Payload.Type != "token_count" || raw == nil || row.Timestamp.After(end) {
			continue
		}
		total, err := decodeCounters(*raw)
		if err != nil {
			return counters{}, false, fmt.Errorf("read cumulative usage: %w", err)
		}
		if row.Timestamp.IsZero() || inside && row.Timestamp.Before(start) {
			return counters{}, false, fmt.Errorf("invalid cumulative timestamp")
		}
		if row.Timestamp.Before(start) {
			baseline, last = total, total
			before = true
			continue
		}
		if !before {
			return counters{}, false, nil
		}
		if total.Input < last.Input || total.Cached < last.Cached || total.Output < last.Output || total.Input-last.Input < total.Cached-last.Cached {
			return counters{}, false, fmt.Errorf("session counters reset during batch")
		}
		last = total
		inside = true
	}
	if err := scanner.Err(); err != nil {
		return counters{}, false, fmt.Errorf("scan session: %w", err)
	}
	return counters{Input: last.Input - baseline.Input, Cached: last.Cached - baseline.Cached, Output: last.Output - baseline.Output}, inside, nil
}

// showUsage reports each role separately for the same measurement window.
func (w *workflow) showUsage(start, end time.Time) error {
	if len(w.Sessions) == 0 {
		fmt.Fprintln(w.out, "Tokens unavailable (supply --session role=path)")
	}
	files := make([]os.FileInfo, 0, len(w.Sessions))
	threads := make(map[string]bool, len(w.Sessions))
	seen := make(map[string]requestUsage)
	for _, arg := range w.Sessions {
		role, path, ok := strings.Cut(arg, "=")
		if !ok || !component.MatchString(role) || path == "" {
			return fmt.Errorf("expected --session role=path")
		}
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("check %s session: %w", role, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file for %s session", role)
		}
		for _, prior := range files {
			if os.SameFile(info, prior) {
				return fmt.Errorf("duplicate session file for %s", role)
			}
		}
		files = append(files, info)
		u, err := usage(path, start, end, seen)
		if err != nil {
			return fmt.Errorf("measure %s session: %w", role, err)
		}
		if u.thread != "" {
			if threads[u.thread] {
				return fmt.Errorf("duplicate session ID for %s", role)
			}
			threads[u.thread] = true
		}
		if u.available {
			c := u.tokens
			fmt.Fprintf(w.out, "%s input=%d cached=%d uncached=%d output=%d total=%d", role, c.Input, c.Cached, c.Input-c.Cached, c.Output, c.Input+c.Output)
		} else {
			fmt.Fprint(w.out, role, " tokens unavailable")
		}
		if u.records {
			fmt.Fprintf(w.out, " source=token_usage_record requests=%d compactions=%d", u.requests, u.compactions)
		} else if u.available {
			fmt.Fprint(w.out, " source=legacy-cumulative")
		}
		elapsed := "unavailable"
		if u.timed > 0 {
			elapsed = u.compactionElapsed.String()
		}
		fmt.Fprintf(w.out, " compaction_elapsed=%s timed_compactions=%d/%d\n", elapsed, u.timed, u.completions)
	}
	return nil
}
