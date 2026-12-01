package binarytoolchain

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// writeFile installs one input or retained result in the private fixture directory.
func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// readFile returns complete fixture bytes, failing the test on read errors.
func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

// interruptQueuedUpdate verifies a process waiting for another writer honors cancellation.
// Linux procfs makes its open directory descriptor observable without production hooks.
func interruptQueuedUpdate(t *testing.T, path string, cmd *exec.Cmd) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("waiting writer observation requires procfs")
	}
	original := readFile(t, path)
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() { _ = cmd.Process.Kill() }()
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	poll := time.NewTicker(5 * time.Millisecond)
	defer poll.Stop()
	descriptors := fmt.Sprintf("/proc/%d/fd", cmd.Process.Pid)
waiting:
	for {
		select {
		case err := <-done:
			t.Fatalf("update exited before acquiring the directory descriptor: %v: %s", err, stderr.Bytes())
		case <-timeout.C:
			t.Fatal("update never opened the locked directory")
		case <-poll.C:
			files, err := os.ReadDir(descriptors)
			if err != nil {
				continue
			}
			for _, file := range files {
				candidate, err := os.Stat(filepath.Join(descriptors, file.Name()))
				if err == nil && os.SameFile(info, candidate) {
					break waiting
				}
			}
		}
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil || !strings.Contains(stderr.String(), "context canceled") {
			t.Fatalf("queued update returned %v: %s", err, stderr.Bytes())
		}
	case <-timeout.C:
		t.Fatal("queued update did not exit on SIGINT while directory remained locked")
	}
	if got := readFile(t, path); !bytes.Equal(got, original) {
		t.Fatal("cancelled queued update changed the lock")
	}
}

// TestLockLifecycle drives the published executable over a temporary local lock.
//
// Failure cases are a repeated initialization, a missing toolchain, stale
// compare-and-swap input, an input bundle naming another tool or archive,
// an invalid nested field, and cancellation while another writer holds the lock.
func TestLockLifecycle(t *testing.T) {
	binary, err := runfiles.Rlocation(os.Getenv("BINARY_TOOLCHAIN"))
	if err != nil {
		t.Fatal(err)
	}
	binary, err = filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(binary) != "binary_toolchain" {
		t.Fatalf("unexpected command name: %s", binary)
	}
	help, err := exec.CommandContext(t.Context(), binary, "--help").CombinedOutput()
	if err != nil || !bytes.Contains(help, []byte("binary_toolchain [command]")) {
		t.Fatalf("binary_toolchain help: %s (%v)", help, err)
	}
	compilerPath, err := runfiles.Rlocation(os.Getenv("COMPILER_BUNDLE"))
	if err != nil {
		t.Fatal(err)
	}
	compiler := readFile(t, compilerPath)
	root := t.TempDir()
	lock := filepath.Join(root, "catalog.json")
	input := filepath.Join(root, "bundle.json")
	makeCommand := func(operation string, args ...string) *exec.Cmd {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), binary, append([]string{operation, "--lock", lock}, args...)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "BUILD_WORKSPACE_DIRECTORY="+root)
		return cmd
	}
	run := func(success bool, operation string, args ...string) []byte {
		t.Helper()
		cmd := makeCommand(operation, args...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		stdout, err := cmd.Output()
		if success != (err == nil) {
			t.Fatalf("%s %v returned %v: %s %s", operation, args, err, stdout, stderr.Bytes())
		}
		if success && !json.Valid(stdout) {
			t.Fatalf("%s returned invalid JSON: %s", operation, stdout)
		}
		return stdout
	}
	run(true, "init")
	original := readFile(t, lock)
	equalJSON(t, original, []byte(`{"toolchains":[],"archives":[]}`))
	run(false, "init")
	if !bytes.Equal(readFile(t, lock), original) {
		t.Fatal("second init overwrote the lock")
	}
	writeFile(t, input, compiler)
	before := digest(original)
	result := run(true, "put", "--toolchain", "compiler", "--input", input, "--expect-sha256", before)
	verifyReceipt(t, result, before, digest(readFile(t, lock)))
	equalJSON(t, run(true, "get", "--toolchain", "compiler"), compiler)

	formatter := []byte(`{"toolchains":[{"name":"formatter","version":"nightly/42"}],"archives":[{"toolchain_name":"formatter","toolchain_version":"nightly/42","archive_name":"host","binaries":[{"name":"fmt","path":"tools/fmt"}]}]}`)
	writeFile(t, input, formatter)
	run(true, "put", "--toolchain", "formatter", "--input", input)
	initial := readFile(t, lock)
	check := run(true, "validate")
	summary := run(true, "inspect")
	for _, out := range [][]byte{check, summary} {
		if !bytes.Contains(out, []byte(digest(initial))) {
			t.Fatalf("missing digest: %s", out)
		}
	}
	if !bytes.Contains(summary, []byte("compiler")) || !bytes.Contains(summary, []byte("nightly/42")) {
		t.Fatalf("missing identities: %s", summary)
	}
	run(false, "get", "--toolchain", "unknown")
	run(false, "get", "--toolchain", "Compiler")
	run(false, "remove", "--toolchain", "unknown")
	run(false, "remove", "--toolchain", "compiler", "--expect-sha256", before)
	run(false, "remove", "--toolchain", "compiler", "--expect-sha256=")
	run(false, "remove", "--toolchain", "compiler", "--json=false")
	run(false, "put", "--toolchain", "compiler", "--input", input)
	for _, bad := range [][]byte{
		[]byte(`{"toolchains":[{"name":"compiler","version":"1"},{"name":"compiler","version":"2"}],"archives":[{"toolchain_name":"compiler","toolchain_version":"2","archive_name":"host"}]}`),
		[]byte(`{"toolchains":`),
		bytes.Replace(compiler, []byte(`"toolchains"`), []byte(`"Toolchains"`), 1),
		bytes.Replace(compiler, []byte(`"name": "compiler"`), []byte(`"name": "compiler", "name": "compiler"`), 1),
		bytes.Replace(compiler, []byte(`"toolchain_name": "compiler"`), []byte(`"toolchain_name": "intruder"`), 1),
		bytes.Replace(compiler, []byte(`"runtime_files"`), []byte(`"runtime_fiels"`), 1),
		bytes.Replace(compiler, []byte(`"runtime_files": []`), []byte(`"runtime_files": null`), 1),
		bytes.Replace(compiler, []byte(`"toolchain": {}`), []byte(`"toolchain": null`), 1),
	} {
		writeFile(t, input, bad)
		run(false, "put", "--toolchain", "compiler", "--input", input)
	}
	if !bytes.Equal(readFile(t, lock), initial) {
		t.Fatal("rejected mutation changed the lock")
	}
	t.Run("interrupt queued removal", func(t *testing.T) { interruptQueuedUpdate(t, lock, makeCommand("remove", "--toolchain", "compiler")) })

	modified := bytes.ReplaceAll(compiler, []byte("current-edition"), []byte("next-edition"))
	writeFile(t, input, modified)
	run(false, "put", "--toolchain", "compiler", "--input", input, "--expect-sha256", before)
	if !bytes.Equal(readFile(t, lock), initial) {
		t.Fatal("stale put changed the lock")
	}
	result = run(true, "put", "--toolchain", "compiler", "--input", input, "--expect-sha256", digest(initial))
	installed := readFile(t, lock)
	verifyReceipt(t, result, digest(initial), digest(installed))
	exported := run(true, "get", "--toolchain", "compiler")
	equalJSON(t, exported, modified)
	equalJSON(t, run(true, "get", "--toolchain", "formatter"), formatter)
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, exported, "", "  "); err != nil {
		t.Fatal(err)
	}
	writeFile(t, input, formatted.Bytes())
	run(true, "put", "--toolchain", "compiler", "--input", input)
	if !bytes.Equal(readFile(t, lock), installed) {
		t.Fatal("put of unmodified exported group rewrote the original bytes")
	}
	before = digest(readFile(t, lock))
	verifyReceipt(t, run(true, "remove", "--toolchain", "compiler", "--expect-sha256", before), before, digest(readFile(t, lock)))
	run(false, "get", "--toolchain", "compiler")
	equalJSON(t, readFile(t, lock), formatter)
	run(true, "put", "--toolchain", "compiler", "--input", input)
	equalJSON(t, run(true, "get", "--toolchain", "compiler"), modified)
	run(true, "validate")
	if _, err := os.Stat(filepath.Join(root, "unexpected-execution")); !os.IsNotExist(err) {
		t.Fatal("CLI executed a stored archive action")
	}
	// The first group has no archive for its declared active version. A caller
	// can still extract the valid sibling to a clean lock for recovery.
	badSelection := []byte(`{"toolchains":[{"name":"broken","version":"missing"},{"name":"ready","version":"1"}],"archives":[{"toolchain_name":"broken","toolchain_version":"historical","archive_name":"host"},{"toolchain_name":"ready","toolchain_version":"1","archive_name":"host"}]}`)
	writeFile(t, lock, badSelection)
	run(false, "validate")
	run(false, "get", "--toolchain", "broken")
	equalJSON(t, run(true, "get", "--toolchain", "ready"), []byte(`{"toolchains":[{"name":"ready","version":"1"}],"archives":[{"toolchain_name":"ready","toolchain_version":"1","archive_name":"host"}]}`))
	if !bytes.Equal(readFile(t, lock), badSelection) {
		t.Fatal("reads modified the invalid source")
	}
	invalid := []byte(`{"toolchains":[],"archives":[{"bad":1}]}`)
	writeFile(t, lock, invalid)
	run(false, "validate")
	if !bytes.Equal(readFile(t, lock), invalid) {
		t.Fatal("validate modified its invalid input")
	}
	// Escaping this otherwise valid action value for HTML would push the
	// exported bundle past the CLI's 32 MiB input limit.
	largeArgument := bytes.Repeat([]byte("&"), 6<<20)
	writeFile(t, lock, bytes.Replace(compiler, []byte("artifacts.invalid/compiler-old.tgz"), largeArgument, 1))
	writeFile(t, input, run(true, "get", "--toolchain", "compiler"))
	writeFile(t, lock, original)
	run(true, "put", "--toolchain", "compiler", "--input", input)
	if !bytes.Contains(readFile(t, lock), largeArgument) {
		t.Fatal("large action argument changed during export and import")
	}
	if dir := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); dir != "" {
		writeFile(t, filepath.Join(dir, "binary_toolchain.json"), installed)
		writeFile(t, filepath.Join(dir, "compiler.json"), exported)
		writeFile(t, filepath.Join(dir, "put.json"), result)
	}
}

// equalJSON compares complete JSON values including list order and arbitrary numeric precision.
func equalJSON(t *testing.T, got, want []byte) {
	t.Helper()
	decode := func(data []byte) any {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		var value any
		if !json.Valid(data) {
			t.Fatalf("invalid JSON: %s", data)
		}
		if err := decoder.Decode(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	if !reflect.DeepEqual(decode(got), decode(want)) {
		t.Fatalf("JSON mismatch:\ngot %s\nwant %s", got, want)
	}
}

// digest computes the lowercase hex digest expected by lock compare-and-swap operations.
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// verifyReceipt checks both the precondition and installed bytes against a command's result.
func verifyReceipt(t *testing.T, output []byte, from, to string) {
	t.Helper()
	var result struct {
		// InputSHA256 identifies the originating bytes.
		InputSHA256 string `json:"inputSha256"`
		// OutputSHA256 identifies the replacement bytes.
		OutputSHA256 string `json:"outputSha256"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	if result.InputSHA256 != from || result.OutputSHA256 != to {
		t.Fatalf("unexpected receipt: %s; expected %s -> %s", output, from, to)
	}
}
