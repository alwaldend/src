package translation

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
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
	// windows holds distinct local compactions with both endpoints measured.
	windows []compactionWindow
	// compactionElapsed sums only measured intervals, independent of token costs.
	compactionElapsed time.Duration
	// activity summarizes sequential execution receipts without retaining command text.
	activity sessionActivity
}

// compactionWindow uses the item's own timestamps, independent of receipt order.
type compactionWindow struct {
	// start marks the beginning of compaction.
	start time.Time
	// end marks its completion.
	end time.Time
}

// timedResponse relates one large dispatch to the previous tool result.
type timedResponse struct {
	// start marks the previous tool return.
	start time.Time
	// end marks dispatch of the new call.
	end time.Time
	// previousStart identifies the preceding exec when its dispatch was observed.
	previousStart time.Time
	// tokens separates cached input and output for this response alone.
	tokens counters
	// overlap counts time covered by at least one measured compaction.
	overlap time.Duration
}

// elapsed excludes measured compactions from the return-to-dispatch interval.
func (r timedResponse) elapsed() time.Duration {
	return r.end.Sub(r.start) - r.overlap
}

// rate estimates output throughput across a positive adjusted interval.
func (r timedResponse) rate() float64 {
	return float64(r.tokens.Output) / r.elapsed().Seconds()
}

// timedOverlap clips chronological compaction windows to the response and
// counts each covered interval once even when two windows overlap.
func (r timedResponse) timedOverlap(windows []compactionWindow) time.Duration {
	span := r.end.Sub(r.start)
	var overlap, coveredThrough time.Duration
	for _, window := range windows {
		start := max(coveredThrough, window.start.Sub(r.start))
		if start >= span {
			break
		}
		end := min(span, window.end.Sub(r.start))
		if end > start {
			overlap += end - start
			coveredThrough = end
		}
	}
	return overlap
}

// sessionActivity relates an outer execution to its nested command receipts.
type sessionActivity struct {
	// call identifies the single in-flight tool call.
	call string
	// started is the dispatch time for the in-flight call.
	started time.Time
	// lookup records whether any command in this call looked up text.
	lookup bool
	// wait records whether a command in this call included a wait flag.
	wait bool
	// observed indicates a usable command receipt for this call.
	observed bool
	// lastResult is the last observed tool return in the measurement window.
	lastResult time.Time
	// previousStart is zero when the last result has no matching exec.
	previousStart time.Time
	// executions counts completed exec calls within the window.
	executions int
	// observedCalls counts completed executions with command evidence.
	observedCalls int
	// lookups counts completed calls with at least one recognized search.
	lookups int
	// lookupElapsed includes all work bundled with a search.
	lookupElapsed time.Duration
	// waits counts observed calls with a wait flag, including mixed calls.
	waits int
	// waitElapsed measures the entire call, including any work alongside waiting.
	waitElapsed time.Duration
	// otherElapsed measures observed calls without a wait flag.
	otherElapsed time.Duration
	// longResponses holds timed responses of at least 1,200 output tokens.
	longResponses []timedResponse
	// longOutput sums output tokens in those responses.
	longOutput int64
	// longElapsed excludes measured compactions between return and dispatch.
	longElapsed time.Duration
}

// requestRecord selects session metadata, usage and execution receipts.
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
		// Call identifies matching tool requests and results.
		Call string `json:"call_id"`
		// Name identifies an outer exec call.
		Name string `json:"name"`
		// Item identifies the operation independently of its provider response.
		Item struct {
			// Type identifies context compactions.
			Type string `json:"type"`
			// ID identifies repeated copies of one item in this thread.
			ID string `json:"id"`
			// Command holds the actual command, including searches inside helpers.
			Command json.RawMessage `json:"command"`
		} `json:"item"`
		// StartedAtMS is the optional start time in Unix milliseconds.
		StartedAtMS *int64 `json:"started_at_ms"`
		// CompletedAtMS is the optional completion time in Unix milliseconds.
		CompletedAtMS *int64 `json:"completed_at_ms"`
	} `json:"payload"`
}

// lookupCommand recognizes common text searches and the book concordance.
var lookupCommand = regexp.MustCompile(`(?:^|[\s;|&($])(?:rg|grep|awk)\s|\bconcordance\b[^\n]*--term\b`)

// waitFlag recognizes both --wait DURATION and --wait=DURATION.
var waitFlag = regexp.MustCompile(`(?:^|\s)--wait(?:\s|=|$)`)

// hereDocument recognizes ordinary shell delimiters for Markdown input.
var hereDocument = regexp.MustCompile(`<<-?[ \t]*['"]?([[:alnum:]_]+)['"]?`)

// commandActivity scans command lines, skipping draft text up to its delimiter.
func commandActivity(command string) (lookup, wait bool) {
	delimiter := ""
	for line := range strings.SplitSeq(command, "\n") {
		if delimiter != "" {
			if strings.TrimLeft(line, "\t") == delimiter {
				delimiter = ""
			}
			continue
		}
		lookup = lookup || lookupCommand.MatchString(line)
		wait = wait || waitFlag.MatchString(line)
		if match := hereDocument.FindStringSubmatch(line); match != nil {
			delimiter = match[1]
		}
	}
	return lookup, wait
}

// recordTool tracks sequential Codex calls. A command may be nested inside a
// helper or batched with other commands. Ignore prose sent on a here-document.
func (u *sessionUsage) recordTool(row requestRecord) {
	a, p := &u.activity, row.Payload
	switch {
	case row.Type == "response_item" && p.Type == "custom_tool_call" && p.Name == "exec":
		a.call, a.started = p.Call, row.Timestamp
		a.lookup, a.wait, a.observed = false, false, false
	case row.Type == "event_msg" && p.Type == "item_completed" && p.Item.Type == "CommandExecution" &&
		p.Thread == u.thread && a.call != "":
		var args []string
		if err := json.Unmarshal(p.Item.Command, &args); err == nil && len(args) > 0 {
			lookup, wait := commandActivity(strings.Join(args, " "))
			a.observed = true
			a.lookup = a.lookup || lookup
			a.wait = a.wait || wait
		}
	case row.Type == "response_item" && (p.Type == "custom_tool_call_output" || p.Type == "function_call_output"):
		a.previousStart = time.Time{}
		if a.call != "" && a.call == p.Call && !row.Timestamp.Before(a.started) {
			a.previousStart = a.started
			a.executions++
			elapsed := row.Timestamp.Sub(a.started)
			if a.observed {
				a.observedCalls++
				if a.wait {
					a.waits++
					a.waitElapsed += elapsed
				} else {
					a.otherElapsed += elapsed
				}
			}
			if a.lookup {
				a.lookups++
				a.lookupElapsed += elapsed
			}
		}
		a.call, a.lastResult = "", row.Timestamp
	}
}

// measureResponse estimates the interval spent producing one large tool call.
// Only link a fresh usage receipt immediately following its dispatch.
func (u *sessionUsage) measureResponse(at time.Time, tokens counters) {
	a := &u.activity
	if a.call == "" || a.lastResult.IsZero() || at.Before(a.started) || at.Sub(a.started) > time.Second {
		return
	}
	if tokens.Output >= 1200 && a.started.After(a.lastResult) {
		a.longResponses = append(a.longResponses, timedResponse{
			start: a.lastResult, end: a.started, previousStart: a.previousStart, tokens: tokens,
		})
	}
	a.lastResult = time.Time{}
}

// summarizeIntervals matches by time after all compaction receipts have arrived.
// Only positive adjusted intervals contribute to the aggregate or ranking.
func (u *sessionUsage) summarizeIntervals() {
	slices.SortFunc(u.windows, func(a, b compactionWindow) int {
		return cmp.Or(a.start.Compare(b.start), a.end.Compare(b.end))
	})
	a := &u.activity
	slices.SortFunc(a.longResponses, func(a, b timedResponse) int {
		return a.start.Compare(b.start)
	})
	windows := u.windows
	measured := a.longResponses[:0]
	for _, response := range a.longResponses {
		for len(windows) > 0 && !windows[0].end.After(response.start) {
			windows = windows[1:]
		}
		response.overlap = response.timedOverlap(windows)
		if elapsed := response.elapsed(); elapsed > 0 && elapsed < math.MaxInt64-a.longElapsed {
			measured = append(measured, response)
			a.longOutput += response.tokens.Output
			a.longElapsed += elapsed
		}
	}
	a.longResponses = measured
	slices.SortFunc(a.longResponses, func(a, b timedResponse) int {
		return cmp.Or(cmp.Compare(a.rate(), b.rate()), a.start.Compare(b.start))
	})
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
	u.windows = append(u.windows, compactionWindow{start: started, end: completed})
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
	u.measureResponse(row.Timestamp, c)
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
				!bytes.Contains(line, []byte(`"call_id"`)) &&
				!bytes.Contains(line, []byte(`"CommandExecution"`)) &&
				!bytes.Contains(line, []byte(`"ContextCompaction"`)) {
				continue
			}
		}
		var row requestRecord
		if err := json.Unmarshal(line, &row); err != nil {
			return sessionUsage{}, fmt.Errorf("decode session record %d: %w", ordinal, err)
		}
		p := row.Payload
		selected := !row.Timestamp.Before(start) && !row.Timestamp.After(end)
		if selected && result.thread != "" {
			result.recordTool(row)
		}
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
			if err := result.countRequest(row, selected, seen); err != nil {
				return sessionUsage{}, fmt.Errorf("session record %d: %w", ordinal, err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return sessionUsage{}, fmt.Errorf("scan session: %w", err)
	}
	result.summarizeIntervals()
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
		if len(u.windows) > 0 {
			elapsed = u.compactionElapsed.String()
		}
		fmt.Fprintf(w.out, " compaction_elapsed=%s timed_compactions=%d/%d\n", elapsed, len(u.windows), u.completions)
		a := u.activity
		if a.executions > 0 || len(a.longResponses) > 0 {
			fmt.Fprintf(w.out, "%s executions=%d", role, a.executions)
			if a.observedCalls > 0 {
				fmt.Fprintf(w.out, " lookup_calls=%d lookup_elapsed=%s", a.lookups, a.lookupElapsed)
			} else {
				fmt.Fprint(w.out, " lookup_calls=unavailable")
			}
			fmt.Fprintf(w.out, " command_coverage=%d/%d", a.observedCalls, a.executions)
			if a.observedCalls > 0 {
				fmt.Fprintf(w.out, " wait_calls=%d wait_call_elapsed=%s other_calls=%d other_call_elapsed=%s",
					a.waits, a.waitElapsed, a.observedCalls-a.waits, a.otherElapsed)
			} else {
				fmt.Fprint(w.out, " wait_calls=unavailable other_calls=unavailable")
			}
			if len(a.longResponses) > 0 {
				fmt.Fprintf(w.out, " long_responses=%d long_output=%d long_elapsed=%s long_tokens_per_second=%.2f",
					len(a.longResponses), a.longOutput, a.longElapsed, float64(a.longOutput)/a.longElapsed.Seconds())
			}
			fmt.Fprintln(w.out)
		}
		u.showIntervals(w.out, role)
	}
	return nil
}

// showIntervals prints compaction times and the five lowest adjusted rates
// without exposing commands, request IDs or draft text.
func (u *sessionUsage) showIntervals(out io.Writer, role string) {
	for i, window := range u.windows {
		fmt.Fprintf(out, "%s compaction_window=%d/%d start=%s end=%s elapsed=%s\n",
			role, i+1, len(u.windows), window.start.UTC().Format(time.RFC3339Nano),
			window.end.UTC().Format(time.RFC3339Nano), window.end.Sub(window.start))
	}
	responses := u.activity.longResponses
	for i, r := range responses[:min(5, len(responses))] {
		previous := "unavailable"
		if !r.previousStart.IsZero() {
			previous = r.start.Sub(r.previousStart).String()
		}
		fmt.Fprintf(out, "%s slow_response=%d/%d start=%s end=%s output=%d cached=%d uncached=%d "+
			"adjusted_elapsed=%s tokens_per_second=%.2f timed_overlap=%s previous_execution=%s\n",
			role, i+1, len(responses), r.start.UTC().Format(time.RFC3339Nano), r.end.UTC().Format(time.RFC3339Nano),
			r.tokens.Output, r.tokens.Cached, r.tokens.Input-r.tokens.Cached, r.elapsed(), r.rate(), r.overlap, previous)
	}
}
