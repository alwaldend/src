package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestNetworkSelection keeps client arguments intact in both modes.
func TestNetworkSelection(t *testing.T) {
	for _, args := range [][]string{nil, {"adb", "shell", "--offline"}} {
		if online, client := networkMode(args); !online || !slices.Equal(args, client) {
			t.Fatalf("default launch changed client %q or disabled networking", args)
		}
		if online, client := networkMode(append([]string{"--offline"}, args...)); online || !slices.Equal(args, client) {
			t.Fatalf("offline launch changed client %q or enabled networking", args)
		}
	}
}

// TestResolver selects an IPv4 nameserver even when the host uses a local stub.
func TestResolver(t *testing.T) {
	dns, err := resolver([]byte("# nameserver 1.1.1.1\nnameserver ::1\nnameserver 127.0.0.53 # stub\n"))
	if err != nil || dns != "127.0.0.53" {
		t.Fatalf("unexpected DNS server %q, err=%v", dns, err)
	}
	if _, err := resolver([]byte("nameserver bogus\n")); err == nil {
		t.Fatal("invalid DNS accepted")
	}
}

// TestConnectEthernet requires a usable default network before starting apps.
func TestConnectEthernet(t *testing.T) {
	for _, id := range []string{"none", "100"} {
		t.Run(id, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			want := []string{
				"su 0 ip link set dev eth1 down",
				"su 0 ip link set dev eth1 name eth2",
				"su 0 ip link set dev eth2 up",
				"dumpsys connectivity",
			}
			err := connectEthernet(ctx, func(args ...string) (string, error) {
				if got := strings.Join(args, " "); len(want) == 0 || got != want[0] {
					t.Fatalf("unexpected guest command %q", got)
				}
				want = want[1:]
				if len(want) == 0 {
					cancel()
					return "Active default network: " + id + "\r\n", nil
				}
				return "", nil
			})
			if len(want) != 0 || id == "none" && !errors.Is(err, context.Canceled) || id == "100" && err != nil {
				t.Fatalf("unexpected handshake, remaining commands %v, error %v", want, err)
			}
		})
	}
}

// TestProvision exercises the two independent setup gates on a new desktop.
func TestProvision(t *testing.T) {
	device, user, home := false, false, false
	shell := func(args ...string) (string, error) {
		switch cmd := strings.Join(args, " "); cmd {
		case "am get-current-user":
			return "12\r\n", nil
		case "settings put global device_provisioned 1":
			device = true
		case "settings --user 12 put secure user_setup_complete 1":
			user = true
		case "am start -S --user 12 -n app.grapheneos.setupwizard/.view.activity.WelcomeActivity":
			if !user || !device {
				t.Fatal("wizard started before both setup flags were written")
			}
			home = true
		default:
			t.Fatalf("unexpected guest command %q", cmd)
		}
		return "", nil
	}
	if err := provision(shell); err != nil {
		t.Fatal(err)
	}
	if !home {
		t.Fatal("did not restart the wizard for the interactive user")
	}
}

// TestWaitHome rejects a wizard that never hands focus to the launcher.
func TestWaitHome(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := waitHome(ctx, func(...string) (string, error) {
		cancel()
		return "mCurrentFocus=Window{u10 app.grapheneos.setupwizard/.WelcomeActivity}\n" +
			"Window{u10 com.android.launcher3/.Launcher}", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a canceled wait for Home, got %v", err)
	}
}

// TestLinkConfig waits until assembly has finished removing legacy links.
func TestLinkConfig(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "1000/1/home")
	kernel := filepath.Join(home, "cuttlefish/instances/cvd-1/logs/kernel.log")
	config := filepath.Join(home, "cuttlefish/assembly/cuttlefish_config.json")
	for _, file := range []string{config, kernel} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		want := file == kernel
		if linked, err := linkConfig(root); err != nil || linked != want {
			t.Fatalf("after %s, linked=%t, err=%v", file, linked, err)
		}
	}
	for _, path := range []string{".cuttlefish_config.json", "cuttlefish_assembly/cuttlefish_config.json", "cuttlefish_runtime/logs/kernel.log"} {
		if _, err := os.Stat(filepath.Join(home, path)); err != nil {
			t.Fatal(err)
		}
	}
}

// TestProvisionFailure prevents a session after an invalid user or failed write.
func TestProvisionFailure(t *testing.T) {
	for _, user := range []string{"0", "unknown", "10"} {
		t.Run(user, func(t *testing.T) {
			denied := errors.New("write denied")
			calls := 0
			err := provision(func(args ...string) (string, error) {
				calls++
				if calls == 1 {
					return user, nil
				}
				if user != "10" || calls > 2 {
					t.Fatalf("unexpected mutation %v", args)
				}
				return "", denied
			})
			if err == nil || user == "10" && !errors.Is(err, denied) {
				t.Fatalf("unexpected error %v", err)
			}
		})
	}
}
