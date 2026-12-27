package translation

import (
	"fmt"
	"strings"
	"testing"
)

// TestSessionIntervals attributes only the measured overlap to a response.
func TestSessionIntervals(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"translator=draft.jsonl", "reviewer=review.jsonl"}
	o.StartTime, o.EndTime = "1970-01-01T00:00:00Z", "1970-01-01T00:01:00Z"
	const compact = `{"type":"event_msg","payload":{"type":"item_completed","thread_id":"private-thread","item":{"type":"ContextCompaction","id":"one"},"started_at_ms":2000,"completed_at_ms":9000}}`
	const receipt = `{"timestamp":"1970-01-01T00:00:40.010Z","type":"token_usage_record","payload":{"thread_id":"private-thread","response_id":"private-response","usage":{"input_tokens":100,"cached_input_tokens":30,"output_tokens":1350}}}`
	rows := []string{
		`{"type":"session_meta","payload":{"id":"private-thread"}}`,
		`{"type":"response_item","timestamp":"1970-01-01T00:00:00Z","payload":{"type":"custom_tool_call","name":"exec","call_id":"private-a"}}`,
		`{"type":"response_item","timestamp":"1970-01-01T01:00:05+01:00","payload":{"type":"custom_tool_call_output","call_id":"private-a"}}`,
		compact, compact,
		`{"type":"response_item","timestamp":"1970-01-01T01:00:40+01:00","payload":{"type":"custom_tool_call","name":"exec","call_id":"private-b","input":"private-draft"}}`,
		receipt, receipt,
		// The second receipt arrives late and overlaps the first by one second.
		strings.NewReplacer("one", "two", "2000", "8000", "9000", "13000").Replace(compact),
		strings.NewReplacer("one", "incomplete", "2000", "null").Replace(compact),
	}
	put(t, "draft.jsonl", strings.Join(rows, "\n"))
	put(t, "review.jsonl", strings.ReplaceAll(rows[0]+"\n"+compact, "private-thread", "private-reviewer"))
	out := turn(t, o, "stats")
	for _, want := range []string{
		"compaction_elapsed=12s timed_compactions=2/3",
		"long_responses=1 long_output=1350 long_elapsed=27s long_tokens_per_second=50.00",
		"translator slow_response=1/1 start=1970-01-01T00:00:05Z end=1970-01-01T00:00:40Z output=1350 cached=30 uncached=70 adjusted_elapsed=27s tokens_per_second=50.00 timed_overlap=8s previous_execution=5s",
		"translator compaction_window=2/2 start=1970-01-01T00:00:08Z end=1970-01-01T00:00:13Z elapsed=5s",
		"reviewer compaction_window=1/1 start=1970-01-01T00:00:02Z end=1970-01-01T00:00:09Z elapsed=7s",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, "private-") || strings.Count(out, " compaction_window=") != 3 || strings.Count(out, " slow_response=") != 1 {
		t.Errorf("unexpected session details in %s", out)
	}

	// A complete response can fall between two partially observed executions.
	o.StartTime = "1970-01-01T00:00:05Z"
	out = turn(t, o, "stats")
	if !strings.Contains(out, "translator executions=0") || !strings.Contains(out, "long_responses=1 long_output=1350 long_elapsed=30s") ||
		!strings.Contains(out, "timed_overlap=5s previous_execution=unavailable") {
		t.Errorf("unexpected coverage at the selection boundaries in %s", out)
	}

	// Overlapping compactions covering the entire gap cannot establish a rate.
	o.StartTime = "1970-01-01T00:00:00Z"
	rows = append(rows,
		strings.NewReplacer("one", "three", "2000", "13000", "9000", "41000").Replace(compact),
		strings.NewReplacer("one", "four", "2000", "38000", "9000", "42000").Replace(compact))
	put(t, "draft.jsonl", strings.Join(rows, "\n"))
	out = turn(t, o, "stats")
	if strings.Contains(out, "slow_response=") || strings.Contains(out, "long_tokens_per_second=") {
		t.Errorf("reported a rate without measured drafting time in %s", out)
	}
}

// TestSlowResponses ranks by adjusted rate and preserves totals beyond the display limit.
func TestSlowResponses(t *testing.T) {
	o := fixture(t)
	o.Entry, o.Limit = "0037", 1
	run(t, o, "prepare", "0037", false)
	o.Sessions = []string{"translator=draft.jsonl"}
	o.StartTime, o.EndTime = "1970-01-01T00:00:00Z", "1970-01-01T00:10:00Z"
	var rows strings.Builder
	rows.WriteString(`{"type":"session_meta","payload":{"id":"local"}}` + "\n")
	// The longest gap is actually the fastest response after compaction.
	rows.WriteString(`{"type":"event_msg","payload":{"type":"item_completed","thread_id":"local","item":{"type":"ContextCompaction","id":"one"},"started_at_ms":0,"completed_at_ms":40000}}` + "\n")
	for i, seconds := range []int{50, 20, 30, 25, 45, 40, 35} {
		output := 1200
		if seconds == 45 {
			output = 2400 // Higher throughput than the shorter 25-second response.
		}
		fmt.Fprintf(&rows, `{"type":"response_item","timestamp":"1970-01-01T00:%02d:00Z","payload":{"type":"function_call_output","call_id":"prior"}}`+"\n", i)
		fmt.Fprintf(&rows, `{"type":"response_item","timestamp":"1970-01-01T00:%02d:%02dZ","payload":{"type":"custom_tool_call","name":"exec","call_id":"%d"}}`+"\n", i, seconds, i)
		fmt.Fprintf(&rows, `{"type":"token_usage_record","timestamp":"1970-01-01T00:%02d:%02dZ","payload":{"thread_id":"local","response_id":"%d","usage":{"input_tokens":50,"cached_input_tokens":0,"output_tokens":%d}}}`+"\n", i, seconds, i, output)
		fmt.Fprintf(&rows, `{"type":"response_item","timestamp":"1970-01-01T00:%02d:%02dZ","payload":{"type":"custom_tool_call_output","call_id":"%d"}}`+"\n", i, seconds+1, i)
	}
	put(t, "draft.jsonl", rows.String())
	out := turn(t, o, "stats")
	if !strings.Contains(out, "long_responses=7 long_output=9600 long_elapsed=3m25s") || strings.Count(out, " slow_response=") != 5 {
		t.Fatalf("unexpected coverage in %s", out)
	}
	for rank, minute := range []int{5, 6, 2, 3, 4} {
		want := fmt.Sprintf("translator slow_response=%d/7 start=1970-01-01T00:%02d:00Z", rank+1, minute)
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if strings.Count(out, "timed_overlap=0s previous_execution=unavailable") != 5 {
		t.Errorf("unmatched prior calls attributed in %s", out)
	}
}
