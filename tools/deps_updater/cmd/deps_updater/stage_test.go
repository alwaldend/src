package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestInterruptedBatchRecovery stops a real apply between two publications, then exercises
// recovery with an intervening user edit and a registered nonconventional lock filename.
func TestInterruptedBatchRecovery(t *testing.T) {
	f := newUpdaterFixture(t)
	const second = "third_party/org_fixture_widget/release-pins.json"
	widget := fixtureLock(t, "widget")
	module := strings.NewReplacer("com_github_mvdan_sh", "org_fixture_widget", "\"shfmt\"", "\"widget\"", "binary_toolchain.json", "release-pins.json").Replace(fixtureModule)
	fixtureWrite(t, filepath.Join(f.root, "third_party/org_fixture_widget/include.MODULE.bazel"), []byte(module), 0o644)
	fixtureWrite(t, filepath.Join(f.root, "MODULE.bazel"), []byte("include(\"//third_party/com_github_mvdan_sh:include.MODULE.bazel\")\ninclude(\"//third_party/org_fixture_widget:include.MODULE.bazel\")\n"), 0o644)
	fixtureWrite(t, filepath.Join(f.root, second), widget, 0o644)
	f.gitCommand(t, "add", ".")
	f.gitCommand(t, "commit", "-qm", "Register a second binary lock")
	before := fixtureRead(t, filepath.Join(f.root, ownerPath))
	dir, err := os.Open(filepath.Dir(filepath.Join(f.root, second)))
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	cmd := f.process(t, "update")
	var diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &diagnostic, &diagnostic
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	defer cmd.Process.Kill()
	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	for bytes.Equal(fixtureRead(t, filepath.Join(f.root, ownerPath)), before) {
		select {
		case err := <-finished:
			t.Fatalf("update ended before first publication: %v: %s", err, diagnostic.String())
		case <-deadline.C:
			t.Fatal("update did not reach first publication")
		case <-time.After(20 * time.Millisecond):
		}
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := <-finished; err == nil {
		t.Fatal("killed update unexpectedly succeeded")
	}
	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	planFile := filepath.Join(f.root, "out", "interrupted-plan.json")
	fixtureWrite(t, planFile, []byte("previous plan"), 0o600)
	if msg := f.run(t, false, "report", "--plan", planFile); !bytes.Contains(msg, []byte("recovery")) ||
		string(fixtureRead(t, planFile)) != "previous plan" || bytes.Equal(fixtureRead(t, filepath.Join(f.root, ownerPath)), before) {
		t.Fatalf("report must preserve the plan and partially published locks until recovery: %s", msg)
	}
	userEdit := append(bytes.Clone(widget), '\n', '\n')
	fixtureWrite(t, filepath.Join(f.root, second), userEdit, 0o644)
	empty := filepath.Join(f.root, "out", "no-updates.json")
	fixtureWrite(t, empty, []byte(`{"schemaVersion":1,"owners":[]}`), 0o644)
	result := f.run(t, false, "update", "--plan", empty)
	if !bytes.Contains(result, []byte("manual recovery")) || !bytes.Equal(fixtureRead(t, filepath.Join(f.root, ownerPath)), before) || !bytes.Equal(fixtureRead(t, filepath.Join(f.root, second)), userEdit) {
		t.Fatalf("recovery should restore the first lock and preserve the edited second lock: %s", result)
	}
	fixtureWrite(t, filepath.Join(f.root, second), widget, 0o644)
	f.run(t, true, "update", "--plan", empty)
	if _, err := os.Stat(filepath.Join(f.root, "out", "deps_updater", "transaction", "recovery.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected completed recovery to remove journal: %v", err)
	}
}
