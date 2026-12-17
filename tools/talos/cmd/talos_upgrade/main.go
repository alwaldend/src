package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/spf13/cobra"
)

// main checks the selected cluster unless the operator explicitly requests an upgrade.
func main() {
	var apply bool
	cmd := &cobra.Command{
		Use:          "talos_upgrade",
		Args:         cobra.ExactArgs(3),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("read upgrade inputs: %w", err)
			}
			var cluster topology
			if err := json.Unmarshal(data, &cluster); err != nil {
				return fmt.Errorf("decode upgrade policy: %w", err)
			}
			image, patch, err := installerInputs(cluster.Inventory, cluster.CA)
			if err != nil {
				return fmt.Errorf("load installer: %w", err)
			}
			config, err := cluster.clientConfig()
			if err != nil {
				return err
			}
			env, err := runfiles.Env()
			if err != nil {
				return fmt.Errorf("resolve talosctl runfiles: %w", err)
			}
			call := func(argv ...string) (string, error) {
				ctx, cancel := context.WithTimeout(cmd.Context(), 35*time.Minute)
				defer cancel()
				var proc *exec.Cmd
				if argv[0] == "resolve" {
					proc = exec.CommandContext(ctx, args[2], argv...)
				} else {
					proc = exec.CommandContext(ctx, args[1], append([]string{"--talosconfig", "/dev/stdin"}, argv...)...)
					proc.Stdin = bytes.NewReader(config)
				}
				proc.Env = append(os.Environ(), env...)
				proc.Stderr = cmd.ErrOrStderr()
				if argv[0] == "upgrade" {
					proc.Stdout = cmd.OutOrStdout()
					if err := proc.Run(); err != nil {
						return "", fmt.Errorf("talosctl upgrade: %w", err)
					}
					return "", nil
				}
				out, err := proc.Output()
				if err != nil {
					return "", fmt.Errorf("run %s: %w", argv[0], err)
				}
				return string(out), nil
			}
			if err := roll(call, cluster, image, patch, apply); err != nil {
				return fmt.Errorf("Talos upgrade: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&apply, "apply", false, "configure registry trust, drain, upgrade and reboot outdated nodes")
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// installerInputs binds a CA to the registry in the pinned inventory.
func installerInputs(inventory, caPath string) (string, string, error) {
	data, err := os.ReadFile(inventory)
	if err != nil {
		return "", "", fmt.Errorf("read inventory: %w", err)
	}
	var pins struct {
		Images []struct{ Repository, Tag, Digest string }
	}
	if err := json.Unmarshal(data, &pins); err != nil {
		return "", "", fmt.Errorf("decode inventory: %w", err)
	}
	if len(pins.Images) != 1 {
		return "", "", fmt.Errorf("expected one installer")
	}
	pin := pins.Images[0]
	image := pin.Repository + ":" + pin.Tag + "@" + pin.Digest
	registry, _, _ := strings.Cut(pin.Repository, "/")
	if !installer.MatchString(image) || !strings.ContainsAny(registry, ".:") {
		return "", "", fmt.Errorf("expected a digest-pinned installer with an explicit registry")
	}
	if caPath == "" {
		return image, "", nil
	}
	ca, err := os.ReadFile(caPath)
	if err != nil {
		return "", "", fmt.Errorf("read registry CA: %w", err)
	}
	if len(bytes.TrimSpace(ca)) == 0 {
		return "", "", fmt.Errorf("empty registry CA")
	}
	patch, err := json.Marshal(map[string]string{"apiVersion": "v1alpha1", "kind": "RegistryTLSConfig", "name": registry, "ca": string(ca)})
	if err != nil {
		return "", "", fmt.Errorf("encode registry trust: %w", err)
	}
	return image, string(patch), nil
}

// topology holds the declared node groups and installer requirements.
type topology struct {
	// ClusterName and Endpoints select the management API independently of host defaults.
	ClusterName string
	Endpoints   []string
	// ControlPlanes and Workers list expected Talos member IDs in rollout order.
	ControlPlanes, Workers []string
	// Inventory and CA are Bazel runfile paths. CA is optional.
	Inventory, CA string
	// Extensions must be present on every node.
	Extensions []string
}

// clientConfig consumes the injected credentials before any child process starts.
func (c topology) clientConfig() ([]byte, error) {
	if c.ClusterName == "" || len(c.Endpoints) == 0 || slices.Contains(c.Endpoints, "") {
		return nil, fmt.Errorf("missing Talos cluster name or endpoint")
	}
	client := map[string]any{"endpoints": c.Endpoints, "nodes": c.Endpoints[:1]}
	for _, field := range []string{"ca", "crt", "key"} {
		name := "TALOS_" + strings.ToUpper(field)
		value := os.Getenv(name)
		if err := os.Unsetenv(name); err != nil {
			return nil, fmt.Errorf("clear %s: %w", name, err)
		}
		if _, err := base64.StdEncoding.DecodeString(value); err != nil || value == "" {
			return nil, fmt.Errorf("missing or invalid %s, check the cluster credential migration", name)
		}
		client[field] = value
	}
	return json.Marshal(map[string]any{
		"context":  c.ClusterName,
		"contexts": map[string]any{c.ClusterName: client},
	})
}

// addresses checks the complete Talos resource stream and orders addresses by declared role and ID.
func (c topology) addresses(stream string) ([]string, error) {
	if len(c.ControlPlanes) == 0 {
		return nil, fmt.Errorf("missing control plane")
	}
	decoder := json.NewDecoder(strings.NewReader(stream))
	byID := make(map[string]string)
	seen := make(map[netip.Addr]bool)
	for {
		var member struct {
			Metadata struct{ ID string }
			Spec     struct {
				MachineType string
				Addresses   []netip.Addr
			}
		}
		if err := decoder.Decode(&member); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode Talos member: %w", err)
		}
		id := member.Metadata.ID
		if id == "" || byID[id] != "" {
			return nil, fmt.Errorf("empty or duplicate member ID %q", id)
		}
		role := member.Spec.MachineType
		controlPlane := role == "controlplane" && slices.Contains(c.ControlPlanes, id)
		worker := role == "worker" && slices.Contains(c.Workers, id)
		if !controlPlane && !worker {
			return nil, fmt.Errorf("unexpected Talos member %q with role %q", id, role)
		}
		for _, addr := range member.Spec.Addresses {
			if !addr.Is4() || !addr.IsPrivate() {
				continue
			}
			if byID[id] != "" || seen[addr] {
				return nil, fmt.Errorf("ambiguous private IPv4 address for %s", id)
			}
			byID[id] = addr.String()
			seen[addr] = true
		}
		if byID[id] == "" {
			return nil, fmt.Errorf("missing private IPv4 address for %s", id)
		}
	}
	var nodes []string
	for _, id := range slices.Concat(c.ControlPlanes, c.Workers) {
		if byID[id] == "" {
			return nil, fmt.Errorf("missing Talos member %q", id)
		}
		nodes = append(nodes, byID[id])
	}
	return nodes, nil
}

// release accepts stable patch tags only.
var release = regexp.MustCompile(`^v([0-9]+\.[0-9]+)\.([0-9]+)$`)

// installer requires a fully qualified OCI repository and an immutable release.
var installer = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*(?::[0-9]+)?(?:/[a-z0-9][a-z0-9._-]*)+:(v[0-9]+\.[0-9]+\.[0-9]+)@sha256:[a-f0-9]{64}$`)

// serverTag matches the server line in talosctl version --short, excluding the client.
var serverTag = regexp.MustCompile(`(?m)^\s*Tag:\s+(\S+)\s*$`)

// inspect rejects missing extensions, ambiguous server or unsupported patch.
func inspect(call func(...string) (string, error), node, target string, required []string) (string, error) {
	out, err := call("version", "--nodes", node, "--short")
	if err != nil {
		return "", fmt.Errorf("read %s version: %w", node, err)
	}
	matches := serverTag.FindAllStringSubmatch(out, 2)
	if len(matches) != 1 {
		return "", fmt.Errorf("expected one server version from %s", node)
	}
	tag := matches[0][1]
	from, to := release.FindStringSubmatch(tag), release.FindStringSubmatch(target)
	if from == nil || to == nil || from[1] != to[1] {
		return "", fmt.Errorf("unsupported patch on %s: %s to %s", node, tag, target)
	}
	current, e1 := strconv.ParseUint(from[2], 10, 32)
	desired, e2 := strconv.ParseUint(to[2], 10, 32)
	if e1 != nil || e2 != nil || current > desired {
		return "", fmt.Errorf("invalid patch or downgrade on %s: %s to %s", node, tag, target)
	}
	if len(required) == 0 {
		return tag, nil
	}
	extensions, err := call("get", "extensions", "--nodes", node)
	if err != nil {
		return "", fmt.Errorf("read %s extensions: %w", node, err)
	}
	fields := strings.Fields(extensions)
	for _, name := range required {
		if !slices.Contains(fields, name) {
			return "", fmt.Errorf("missing extension %s on %s", name, node)
		}
	}
	return tag, nil
}

// roll checks the entire cluster before any mutation and between reboots.
func roll(call func(...string) (string, error), cluster topology, image, patch string, apply bool) error {
	client, err := call("version", "--client", "--short")
	if err != nil {
		return fmt.Errorf("read pinned client version: %w", err)
	}
	fields := strings.Fields(client)
	if len(fields) != 3 || fields[0] != "Client:" || fields[1] != "Talos" || !release.MatchString(fields[2]) {
		return fmt.Errorf("unexpected talosctl client version")
	}
	target := fields[2]
	match := installer.FindStringSubmatch(image)
	if match == nil || match[1] != target {
		return fmt.Errorf("expected an installer pinned by digest for %s", target)
	}
	fmt.Printf("Installer %s\n", image)
	check := func() ([]string, error) {
		if _, err := call("health", "--wait-timeout", "10m"); err != nil {
			return nil, fmt.Errorf("cluster health: %w", err)
		}
		members, err := call("get", "members", "-o", "json")
		if err != nil {
			return nil, fmt.Errorf("discover Talos members: %w", err)
		}
		return cluster.addresses(members)
	}
	nodes, err := check()
	if err != nil {
		return fmt.Errorf("preflight: %w", err)
	}
	var pending []string
	for _, node := range nodes {
		tag, err := inspect(call, node, target, cluster.Extensions)
		if err != nil {
			return fmt.Errorf("preflight: %w", err)
		}
		fmt.Printf("%s running %s, target %s\n", node, tag, target)
		if tag != target {
			pending = append(pending, node)
		}
	}
	ref, digest, _ := strings.Cut(image, "@")
	if len(pending) > 0 {
		resolved, err := call("resolve", "--registry-config", "/dev/null", ref)
		if err != nil {
			return fmt.Errorf("resolve published installer: %w", err)
		}
		if strings.TrimSpace(resolved) != digest {
			return fmt.Errorf("published installer digest differs from inventory")
		}
	}
	if !apply {
		fmt.Printf("Check only. %d node(s) need an upgrade.\n", len(pending))
		return nil
	}
	// The CRI stores digest-pinned images without the tag. Talos looks up this exact name.
	pinned := strings.TrimSuffix(ref, ":"+target) + "@" + digest
	for _, node := range pending {
		if patch != "" {
			if _, err := call("patch", "machineconfig", "--nodes", node, "--mode=no-reboot", "--patch", patch); err != nil {
				return fmt.Errorf("configure registry trust on %s: %w", node, err)
			}
		}
		if _, err := call("upgrade", "--nodes", node, "--image", pinned, "--drain=true", "--wait=true"); err != nil {
			return fmt.Errorf("upgrade %s: %w", node, err)
		}
		current, err := check()
		if err != nil {
			return fmt.Errorf("after upgrading %s: %w", node, err)
		}
		if !slices.Equal(nodes, current) {
			return fmt.Errorf("Talos member addresses changed after upgrading %s", node)
		}
		tag, err := inspect(call, node, target, cluster.Extensions)
		if err != nil {
			return fmt.Errorf("verify upgrade: %w", err)
		}
		if tag != target {
			return fmt.Errorf("%s still running %s, expected %s", node, tag, target)
		}
		fmt.Printf("%s verified at %s\n", node, target)
	}
	return nil
}
