package main

import (
	"bufio"
	"context"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// TestConnected exercises both launchers without sharing a developer's session.
func TestConnected(t *testing.T) {
	root := t.TempDir()
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", root)
	t.Setenv("HOME", root)
	ctx, cancel := context.WithTimeout(t.Context(), 17*time.Minute)
	defer cancel()
	launcher, err := runfiles.Rlocation(flag.Arg(0))
	if err != nil {
		t.Fatal(err)
	}
	deployer, err := runfiles.Rlocation(flag.Arg(1))
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{flag.Arg(2), "--headless"}, flag.Args()[3:]...)
	cmd := exec.CommandContext(ctx, launcher, args...)
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 15 * time.Second
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	messages, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var applied, reapplied bool
	var failure string
	lines := bufio.NewScanner(messages)
	for lines.Scan() {
		line := lines.Text()
		if strings.HasPrefix(line, "Isolated Talos boot.") {
			t.Error("connected_test requires network.isolated: false and no --isolated flag")
			cancel()
		}
		// Keep the launcher's error without dumping guest or client logs.
		if strings.HasPrefix(line, "Error: ") {
			failure = line
		}
		if line == "namespace/kubernetes-desktop" {
			applied = true
		}
		if strings.HasPrefix(line, "Desktop cluster ready.") {
			result, err := exec.CommandContext(ctx, deployer, "deploy").Output()
			reapplied = err == nil && strings.Contains(string(result), "namespace/kubernetes-desktop")
			if _, err := io.WriteString(input, "\x01x"); err != nil {
				t.Error("could not stop guest")
				cancel()
			}
		}
	}
	if err := lines.Err(); err != nil {
		t.Error(err)
		cancel()
	}
	err = cmd.Wait()
	if t.Failed() {
		return // The failure that triggered cancellation is already reported.
	}
	if err != nil {
		t.Fatalf("connected launcher failed: %v, %s", err, failure)
	}
	if !applied || !reapplied {
		t.Fatalf("initial apply=%t, reapply=%t", applied, reapplied)
	}
	if _, err := os.Stat(filepath.Join(root, "out", "kubernetes-desktop")); !os.IsNotExist(err) {
		t.Fatal("desktop session survived guest shutdown")
	}
	evidence := filepath.Join(os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"), "deployment.log")
	if err := os.WriteFile(evidence, []byte("namespace/kubernetes-desktop applied and reapplied\nsession removed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}
