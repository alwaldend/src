package talos

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBootstrap checks the authenticated sequence and private kubeconfig handoff.
func TestBootstrap(t *testing.T) {
	session := t.TempDir()
	address := netip.MustParseAddr("10.0.2.31")
	var calls []string
	run := func(ctx context.Context, args ...string) ([]byte, error) {
		calls = append(calls, args[0])
		for _, want := range []string{"--talosconfig " + filepath.Join(session, "talosconfig"), "--endpoints 127.0.0.1:51001", "--nodes 10.0.2.31"} {
			if !strings.Contains(strings.Join(args, " "), want) {
				t.Fatalf("missing %s in %v", want, args)
			}
		}
		switch args[0] {
		case "service":
			if args[1] != "etcd" {
				t.Fatalf("unexpected service %s", args[1])
			}
			switch len(calls) {
			case 1:
				return nil, errors.New("not ready")
			case 2:
				return []byte("STATE    Waiting\nEVENTS   [Waiting]: Waiting for service \"cri\" to be \"up\"\n"), nil
			case 3:
				return []byte("ID       etcd\nSTATE    Preparing\nHEALTH   ?\n"), nil
			default:
				t.Fatal("continued polling after etcd reached Preparing")
			}
		case "kubeconfig":
			if !strings.Contains(strings.Join(args, " "), "--merge=false -") {
				t.Fatal("expected standalone kubeconfig")
			}
			return []byte("kind: Config"), nil
		}
		return nil, nil
	}
	if err := bootstrap(t.Context(), session, address, 51001, run); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(calls, ","); got != "service,service,service,bootstrap,kubeconfig" {
		t.Fatalf("unexpected command sequence %s", got)
	}
	path := filepath.Join(session, "kubeconfig")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "kind: Config" {
		t.Fatal("missing session kubeconfig")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("expected owner-only kubeconfig")
	}
}

// TestBootstrapFailure checks that an ambiguous bootstrap failure is never retried.
func TestBootstrapFailure(t *testing.T) {
	session := t.TempDir()
	failure := errors.New("lost reply")
	var calls []string
	run := func(ctx context.Context, args ...string) ([]byte, error) {
		calls = append(calls, args[0])
		if len(calls) > 2 {
			t.Fatal("unexpected retry")
		}
		if args[0] == "bootstrap" {
			return nil, failure
		}
		return []byte("STATE    Preparing\n"), nil
	}
	err := bootstrap(t.Context(), session, netip.MustParseAddr("10.0.2.21"), 51002, run)
	if !errors.Is(err, failure) || strings.Join(calls, ",") != "service,bootstrap" {
		t.Fatalf("expected one failed bootstrap, got %v, %v", calls, err)
	}
	if _, err := os.Stat(filepath.Join(session, "kubeconfig")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unexpected kubeconfig after bootstrap failure")
	}
}

// TestCancelledBootstrap checks that a guest exit ends the readiness wait.
func TestCancelledBootstrap(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	run := func(ctx context.Context, args ...string) ([]byte, error) {
		if args[0] != "service" {
			t.Fatalf("unexpected command %s after cancellation", args[0])
		}
		cancel()
		return nil, errors.New("unavailable")
	}
	err := bootstrap(ctx, t.TempDir(), netip.MustParseAddr("10.0.2.31"), 51001, run)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
