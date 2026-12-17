package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Talos streams one JSON resource per member, in no guaranteed order.
const members = `{"metadata":{"id":"worker"},"spec":{"machineType":"worker","addresses":["fd00::2","10.0.0.2"]}}
{"metadata":{"id":"cp"},"spec":{"machineType":"controlplane","addresses":["10.0.0.1"]}}`

// TestRoll simulates node reboots and checks the observable upgrade order.
func TestRoll(t *testing.T) {
	for _, tc := range []struct {
		// name describes the cluster state.
		name string
		// cp and worker are the initial server tags.
		cp, worker string
		// failure selects the failing operation after a reboot.
		failure string
		// apply enables changes.
		apply bool
		// want lists nodes receiving an upgrade.
		want []string
		// failed indicates an unsafe rollout.
		failed bool
	}{
		{"preview", "v1.14.7", "v1.14.7", "", false, nil, false},
		{"upgrade", "v1.14.7", "v1.14.7", "", true, []string{"10.0.0.1", "10.0.0.2"}, false},
		{"resume", "v1.14.8", "v1.14.7", "", true, []string{"10.0.0.2"}, false},
		{"current", "v1.14.8", "v1.14.8", "", true, nil, false},
		{"downgrade", "v1.14.7", "v1.14.10", "", true, nil, true},
		{"minor", "v1.14.7", "v1.13.8", "", true, nil, true},
		{"unknown", "v1.14.7", "unknown", "", true, nil, true},
		{"health", "v1.14.7", "v1.14.7", "health", true, []string{"10.0.0.1"}, true},
		{"no agent", "v1.14.7", "v1.14.7", "agent", true, []string{"10.0.0.1"}, true},
		{"unchanged", "v1.14.7", "v1.14.7", "version", true, []string{"10.0.0.1"}, true},
		{"preview unpublished", "v1.14.7", "v1.14.7", "digest", false, nil, true},
		{"wrong digest", "v1.14.7", "v1.14.7", "digest", true, nil, true},
		{"missing member", "v1.14.7", "v1.14.7", "missing", true, nil, true},
		{"role drift", "v1.14.7", "v1.14.7", "role", true, nil, true},
		{"address drift", "v1.14.7", "v1.14.7", "drift", true, []string{"10.0.0.1"}, true},
		{"trust error", "v1.14.7", "v1.14.7", "trust", true, nil, true},
		{"upgrade error", "v1.14.7", "v1.14.7", "upgrade", true, []string{"10.0.0.1"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			image := "registry.example.org/os/installer:v1.14.8@sha256:" + strings.Repeat("a", 64)
			tags := map[string]string{"10.0.0.1": tc.cp, "10.0.0.2": tc.worker}
			var got []string
			healthy := false
			var trusted []string
			call := func(args ...string) (string, error) {
				switch args[0] {
				case "health":
					if len(got) > 0 && tc.failure == "health" {
						return "", errors.New("unhealthy")
					}
					healthy = true
					return "", nil
				case "version":
					if args[1] == "--client" {
						return "Client:\nTalos v1.14.8\n", nil
					}
					return "Client:\nTalos v1.14.8\nServer:\n Tag: " + tags[args[2]] + "\n", nil
				case "get":
					if args[1] == "members" {
						if !slices.Equal(args, []string{"get", "members", "-o", "json"}) {
							t.Fatalf("unexpected discovery %v", args)
						}
						switch tc.failure {
						case "missing":
							return strings.Split(members, "\n")[1], nil
						case "role":
							return strings.ReplaceAll(members, "controlplane", "worker"), nil
						case "drift":
							if len(got) > 0 {
								return strings.ReplaceAll(members, "10.0.0.2", "10.0.0.3"), nil
							}
						}
						return members, nil
					}
					if len(got) > 0 && tc.failure == "agent" {
						return "", nil
					}
					return "runtime ExtensionStatus 0 1 example-agent 0.4.0", nil
				case "resolve":
					if tc.failure == "digest" {
						return "sha256:wrong", nil
					}
					return "sha256:" + strings.Repeat("a", 64), nil
				case "patch":
					if args[1] != "machineconfig" || !slices.Contains(args, "--mode=no-reboot") || !slices.Contains(args, "registry-patch") {
						t.Fatalf("unexpected trust patch %v", args)
					}
					trusted = append(trusted, args[3])
					if tc.failure == "trust" {
						return "", errors.New("trust failed")
					}
					return "", nil
				case "upgrade":
					if !slices.Equal(trusted, append(slices.Clone(got), args[2])) || !healthy || !slices.Contains(args, "--drain=true") || !slices.Contains(args, "--wait=true") || !slices.Contains(args, "registry.example.org/os/installer@sha256:"+strings.Repeat("a", 64)) {
						t.Fatalf("unsafe request %v", args)
					}
					healthy = false
					got = append(got, args[2])
					if tc.failure == "upgrade" {
						return "", errors.New("failed")
					}
					if tc.failure != "version" {
						tags[args[2]] = "v1.14.8"
					}
					return "", nil
				default:
					t.Fatalf("unexpected %v", args)
					return "", nil
				}
			}
			err := roll(call, topology{ControlPlanes: []string{"cp"}, Workers: []string{"worker"}, Extensions: []string{"example-agent"}}, image, "registry-patch", tc.apply)
			if (err != nil) != tc.failed || !slices.Equal(got, tc.want) || (tc.failure != "trust" && !slices.Equal(trusted, got)) || (err == nil && !healthy) {
				t.Fatalf("upgrades %v, health %v, error %v", got, healthy, err)
			}
		})
	}
}

// TestInstaller rejects missing, mutable and mismatched installers before any node call.
func TestInstaller(t *testing.T) {
	for _, image := range []string{"", "registry.example.org/os/installer:v1.14.8", "registry.example.org/os/installer:v1.14.7@sha256:" + strings.Repeat("a", 64), "registry.example.org/os/installer:v1.14.8@sha256:abc"} {
		call := func(args ...string) (string, error) {
			if !slices.Equal(args, []string{"version", "--client", "--short"}) {
				t.Fatalf("unexpected call %v", args)
			}
			return "Client:\nTalos v1.14.8\n", nil
		}
		if err := roll(call, topology{ControlPlanes: []string{"cp"}, Workers: []string{"worker"}, Extensions: []string{"example-agent"}}, image, "registry-patch", true); err == nil {
			t.Fatalf("accepted %q", image)
		}
	}
}

// TestOtherCluster upgrades without a private CA or required extensions.
func TestOtherCluster(t *testing.T) {
	digest := "sha256:" + strings.Repeat("b", 64)
	image := "registry.example.org:5000/os/installer:v1.14.8@" + digest
	var upgraded []string
	call := func(args ...string) (string, error) {
		switch args[0] {
		case "version":
			if args[1] == "--client" {
				return "Client: Talos v1.14.8", nil
			}
			if slices.Contains(upgraded, args[2]) {
				return "Tag: v1.14.8", nil
			}
			return "Tag: v1.14.7", nil
		case "resolve":
			if args[len(args)-1] != "registry.example.org:5000/os/installer:v1.14.8" {
				t.Fatalf("unexpected release lookup %v", args)
			}
			return digest, nil
		case "get":
			if args[1] != "members" {
				t.Fatalf("unexpected query %v", args)
			}
			return members + `{"metadata":{"id":"second"},"spec":{"machineType":"controlplane","addresses":["10.0.0.3"]}}`, nil
		case "health":
			if !slices.Equal(args, []string{"health", "--wait-timeout", "10m"}) {
				t.Fatalf("expected native health discovery, got %v", args)
			}
			return "", nil
		case "upgrade":
			if !slices.Contains(args, "registry.example.org:5000/os/installer@"+digest) {
				t.Fatalf("containerd has no such installer %v", args)
			}
			upgraded = append(upgraded, args[2])
			return "", nil
		default:
			t.Fatalf("unexpected operation %v", args)
			return "", nil
		}
	}
	if err := roll(call, topology{ControlPlanes: []string{"second", "cp"}, Workers: []string{"worker"}}, image, "", true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(upgraded, []string{"10.0.0.3", "10.0.0.1", "10.0.0.2"}) {
		t.Fatalf("upgrade order %v", upgraded)
	}
}

// TestPolicy checks inventory resolution and CA scoping before any node call.
func TestPolicy(t *testing.T) {
	dir := t.TempDir()
	write := func(name, contents string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	inventory := write("installer", `{"images":[{"repository":"registry.example.org/os/installer","tag":"v1.14.8","digest":"sha256:`+strings.Repeat("a", 64)+`"}]}`)
	ca := write("ca", "test CA")
	unqualified := write("unqualified", `{"images":[{"repository":"os/installer","tag":"v1.14.8","digest":"sha256:`+strings.Repeat("a", 64)+`"}]}`)
	if _, _, err := installerInputs(unqualified, ca); err == nil {
		t.Fatal("accepted a repository without an explicit registry")
	}
	image, patch, err := installerInputs(inventory, ca)
	var config map[string]string
	if err != nil || json.Unmarshal([]byte(patch), &config) != nil || config["name"] != "registry.example.org" || config["ca"] != "test CA" {
		t.Fatalf("registry patch %q: %v", patch, err)
	}
	if ref, patch, err := installerInputs(inventory, ""); err != nil || patch != "" || ref != image {
		t.Fatalf("unexpected public registry inputs %q %q: %v", ref, patch, err)
	}
}

// TestMembership rejects ambiguous or incomplete Talos discovery responses.
func TestMembership(t *testing.T) {
	cluster := topology{ControlPlanes: []string{"cp"}, Workers: []string{"worker"}}
	for name, stream := range map[string]string{
		"empty":           "",
		"truncated":       members + "{",
		"missing":         strings.Split(members, "\n")[1],
		"duplicate ID":    members + members,
		"unexpected ID":   members + `{"metadata":{"id":"extra"},"spec":{"machineType":"worker","addresses":["10.0.0.3"]}}`,
		"role change":     strings.ReplaceAll(members, "controlplane", "worker"),
		"shared IP":       strings.ReplaceAll(members, "10.0.0.2", "10.0.0.1"),
		"multiple IPs":    strings.ReplaceAll(members, "fd00::2", "10.0.0.3"),
		"no private IPv4": strings.ReplaceAll(members, "10.0.0.2", "192.0.2.2"),
	} {
		t.Run(name, func(t *testing.T) {
			if nodes, err := cluster.addresses(stream); err == nil {
				t.Fatalf("accepted %v", nodes)
			}
		})
	}
}

// TestClientConfig verifies cluster isolation and rejects missing credentials.
func TestClientConfig(t *testing.T) {
	for _, name := range []string{"east", "west"} {
		t.Run(name, func(t *testing.T) {
			cluster := topology{ClusterName: name, Endpoints: []string{name + ".example.org", "backup.example.org"}}
			t.Setenv("TALOSCONFIG", "/unrelated/config")
			t.Setenv("TALOS_CA", "Y2E=")
			t.Setenv("TALOS_CRT", "Y3J0")
			t.Setenv("TALOS_KEY", "a2V5")
			config, err := cluster.clientConfig()
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Context  string
				Contexts map[string]struct {
					Endpoints, Nodes []string
					CA, Crt, Key     string
				}
			}
			if err := json.Unmarshal(config, &got); err != nil {
				t.Fatal(err)
			}
			ctx := got.Contexts[name]
			if got.Context != name || len(got.Contexts) != 1 || !slices.Equal(ctx.Endpoints, cluster.Endpoints) || !slices.Equal(ctx.Nodes, cluster.Endpoints[:1]) || ctx.CA != "Y2E=" || ctx.Crt != "Y3J0" || ctx.Key != "a2V5" {
				t.Fatal("wrong client context")
			}
			for _, key := range []string{"TALOS_CA", "TALOS_CRT", "TALOS_KEY"} {
				if _, exists := os.LookupEnv(key); exists {
					t.Fatalf("%s would leak to subprocesses", key)
				}
			}
			if _, err := cluster.clientConfig(); err == nil {
				t.Fatal("accepted missing credentials")
			}
		})
	}
}
