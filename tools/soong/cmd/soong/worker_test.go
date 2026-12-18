package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestWorker exercises two serial builds, incompatible configurations, failure and restart.
func TestWorker(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "checkout")
	entry := filepath.Join(root, "build/soong/soong_ui.bash")
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	const driver = `#!/bin/bash
set -eu
echo "driver stdout"
echo "driver stderr" >&2
state=cold
if [[ -f "$OUT_DIR/intermediate" ]]; then state=warm; fi
echo data >"$OUT_DIR/intermediate"
[[ ! -e "$HOME/dirty" && ! -e "$TMPDIR/dirty" ]]
echo dirty >"$HOME/dirty"
echo dirty >"$TMPDIR/dirty"
read -r value <input
if [[ "$value" == eight ]]; then [[ "$4" == -j8 ]]; fi
if [[ "$value" == four ]]; then [[ "$4" == -j && "$5" == 4 ]]; fi
if [[ "$value" == fail ]]; then
    echo partial >"$OUT_DIR/result"
    exit 23
fi
[[ ! -e "$OUT_DIR/result" ]]
if [[ "$value" == missing ]]; then exit 0; fi
echo "state=$state" >&2
echo "$value" >"$OUT_DIR/result"
`
	if err := os.WriteFile(entry, []byte(driver), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := configuration{Root: root, Output: filepath.Join(root, "dest"), Artifacts: []string{"result"}}
	base := t.TempDir()
	w := worker{}
	t.Cleanup(func() {
		if err := w.reset(); err != nil {
			t.Error(err)
		}
	})
	request := func(input, state string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "input"), []byte(input+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		resp := w.handle(t.Context(), requestMessage{Arguments: []string{string(raw)}, RequestID: 19})
		if resp.RequestID != 19 || !strings.Contains(resp.Output, "driver stdout") || !strings.Contains(resp.Output, "driver stderr") {
			t.Fatalf("bad response: %+v", resp)
		}
		if state == "" {
			if _, err := os.Stat(filepath.Join(cfg.Output, "result")); !os.IsNotExist(err) {
				t.Fatalf("unexpected artifact after %s: %v", input, err)
			}
			if resp.ExitCode == 0 {
				t.Fatalf("accepted %s", input)
			}
			return
		}
		if resp.ExitCode != 0 || !strings.Contains(resp.Output, "state="+state) {
			t.Fatal(resp.Output)
		}
		artifact := filepath.Join(cfg.Output, "result")
		got, err := os.ReadFile(artifact)
		if err != nil || string(got) != input+"\n" {
			t.Fatalf("artifact %q, want %q: %v", got, input, err)
		}
		if state == "warm" {
			clean := cfg
			clean.Output = t.TempDir()
			var log bytes.Buffer
			if err := build(t.Context(), clean, "", &log); err != nil {
				t.Fatal(err)
			}
			cold, err := os.ReadFile(filepath.Join(clean.Output, "result"))
			if err != nil || !strings.Contains(log.String(), "state=cold") || !bytes.Equal(cold, got) {
				t.Fatalf("clean build %q, warm build %q, log %q: %v", cold, got, log.String(), err)
			}
		}
		if err := os.Remove(artifact); err != nil {
			t.Fatal(err)
		}
	}
	request("first", "cold")
	request("edit", "warm")
	cfg.Goals = []string{"-j8"}
	request("eight", "warm")
	cfg.Goals = []string{"-j", "4"}
	request("four", "warm")
	cfg.Goals = []string{"systemimage"}
	request("goal", "cold")
	cfg.Environment = []string{"TARGET_PRODUCT=another"}
	request("switch", "cold")
	request("missing", "")
	request("retry", "cold")
	request("fail", "")
	request("again", "warm")
	if err := w.reset(); err != nil {
		t.Fatal(err)
	}
	request("restart", "cold")
	if err := w.reset(); err != nil {
		t.Fatal(err)
	}
	cfg.Root = ""
	cfg.CheckoutLock = filepath.Join(repo, "checkout.lock")
	if err := os.WriteFile(cfg.CheckoutLock, []byte(`["original"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	w = worker{base: base}
	request("fail", "")
	if err := w.reset(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.CheckoutLock, []byte(`["updated"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	w = worker{base: base}
	request("resume", "warm")
	cfg.Goals = []string{"-j8", "systemimage"}
	w = worker{base: base}
	request("eight", "warm")
	cfg.Environment = nil
	request("different-product", "cold")
	tool := filepath.Join(root, "tool")
	cfg.Tools = []string{tool}
	for _, content := range []string{"one", "two"} {
		if err := os.WriteFile(tool, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		request(content, "cold")
	}
}

// TestStateLock verifies that a competing request cannot clear a live artifact.
func TestStateLock(t *testing.T) {
	base := t.TempDir()
	cfg := configuration{Artifacts: []string{"result"}}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := statePath(base, string(raw), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(out, "result")
	if err := os.WriteFile(artifact, []byte("building"), 0o600); err != nil {
		t.Fatal(err)
	}
	lock, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	w := worker{base: base}
	resp := w.handle(t.Context(), requestMessage{Arguments: []string{string(raw)}})
	if resp.ExitCode == 0 || !strings.Contains(resp.Output, "lock persistent output") {
		t.Fatalf("competing worker response: %+v", resp)
	}
	if got, err := os.ReadFile(artifact); err != nil || string(got) != "building" {
		t.Fatalf("live artifact %q: %v", got, err)
	}
}

// TestProtocol checks error framing and shutdown on EOF.
func TestProtocol(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("{\"arguments\":[],\"requestId\":7}\n{\"arguments\":[\"bad\"],\"requestId\":8}\n")
	if err := serve(t.Context(), input, &output, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for _, id := range []int{7, 8} {
		var response responseMessage
		if err := dec.Decode(&response); err != nil || response.RequestID != id || response.ExitCode == 0 {
			t.Fatalf("response %+v: %v", response, err)
		}
	}
}

// TestLogTail keeps the failure at the end of a large build log.
func TestLogTail(t *testing.T) {
	var log diagnostics
	for _, data := range []string{strings.Repeat("x", 100000), "final error"} {
		if n, err := log.Write([]byte(data)); err != nil || n != len(data) {
			t.Fatalf("write: %d, %v", n, err)
		}
	}
	if log.tail.Len() > 64<<10 || !strings.HasSuffix(log.tail.String(), "final error") {
		t.Fatalf("unexpected tail length %d", log.tail.Len())
	}
}
