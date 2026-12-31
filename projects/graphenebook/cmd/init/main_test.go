package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"
)

// TestRestart checks the delay and a failed reset without rebooting the test host.
func TestRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var report strings.Builder
		start := time.Now()
		calls := 0
		restart(&report, func(cmd int) error {
			calls++
			if cmd != syscall.LINUX_REBOOT_CMD_RESTART || time.Since(start) != 20*time.Second {
				t.Errorf("reboot command %#x after %s", cmd, time.Since(start))
			}
			if report.String() != "Restarting in 20s\n" {
				t.Errorf("missing restart notice, got %q", report.String())
			}
			return syscall.EPERM
		})
		if calls != 1 || !strings.Contains(report.String(), syscall.EPERM.Error()) {
			t.Fatalf("got %d requests and report %q", calls, report.String())
		}
	})
}

// TestDevices checks Linux's NUL-terminated model and block device names.
func TestDevices(t *testing.T) {
	sys := fstest.MapFS{
		"firmware/devicetree/base/model": {Data: []byte("ASUS Zenbook A14 (UX3407NA)\x00")},
		"block/loop0":                    {},
		"block/nvme0n1":                  {Mode: fs.ModeSymlink},
	}
	var report strings.Builder
	reportDevices(&report, sys)
	if got, want := report.String(), "Board: ASUS Zenbook A14 (UX3407NA)\nNVMe: nvme0n1\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestLateNVMe checks that a namespace can appear after the first scan.
func TestLateNVMe(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "block"), 0o755); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		time.AfterFunc(time.Second, func() {
			if err := os.Symlink("../devices/nvme", filepath.Join(dir, "block", "nvme1n1")); err != nil {
				t.Error(err)
			}
		})
		var report strings.Builder
		reportDevices(&report, os.DirFS(dir))
		if !strings.Contains(report.String(), "NVMe: nvme1n1\n") {
			t.Fatalf("unexpected report %q", report.String())
		}
	})
}

// TestNoNVMe checks that another disk cannot cause a false positive or stall boot.
func TestNoNVMe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sys := fstest.MapFS{"block/sda": {}}
		var report strings.Builder
		start := time.Now()
		reportDevices(&report, sys)
		if !strings.Contains(report.String(), "NVMe: none detected\n") {
			t.Fatalf("unexpected report %q", report.String())
		}
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Fatalf("NVMe discovery took %s, want 5s", elapsed)
		}
	})
}
