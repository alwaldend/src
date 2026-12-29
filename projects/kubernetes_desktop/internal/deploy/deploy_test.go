package deploy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/goccy/go-yaml"
)

// manifestsRunfile locates the editable development Kustomization without building an image.
var manifestsRunfile string

// TestRender runs the pinned client offline against the development resources.
func TestRender(t *testing.T) {
	client, err := runfiles.Rlocation(kubectlRunfile)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := manifestRoot(manifestsRunfile)
	if err != nil {
		t.Fatal(err)
	}
	env, err := runfiles.Env()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), client, "kustomize", dir)
	cmd.Env = append(env, "HOME="+t.TempDir(), "PATH="+os.Getenv("PATH"))
	rendered, err := cmd.Output()
	if err != nil {
		t.Fatalf("render development manifests: %v", err)
	}
	name, ns, err := desktopDeployment(rendered)
	if err != nil {
		t.Fatal(err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(rendered))
	var namespace bool
	var desktops int
	for {
		var resource struct {
			// Kind identifies the resource type.
			Kind string `yaml:"kind"`
			// Metadata carries the Kubernetes object name.
			Metadata objectMetadata `yaml:"metadata"`
			// Spec contains the deployment's device ownership policy.
			Spec struct {
				// Replicas is the requested number of desktops.
				Replicas int `yaml:"replicas"`
				// Strategy controls replacement of the previous desktop.
				Strategy struct {
					// Type determines whether two desktops may overlap on update.
					Type string `yaml:"type"`
				} `yaml:"strategy"`
			} `yaml:"spec"`
		}
		if err := decoder.Decode(&resource); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal("invalid rendered Kubernetes resource")
		}
		if resource.Kind == "Namespace" && resource.Metadata.Name == ns {
			namespace = resource.Metadata.Labels["pod-security.kubernetes.io/enforce"] == "privileged"
		}
		if resource.Kind == "Deployment" && resource.Metadata.Name == name && resource.Metadata.Namespace == ns {
			desktops++
			if resource.Spec.Replicas != 1 || resource.Spec.Strategy.Type != "Recreate" {
				t.Error("only one GNOME session may own the guest display during updates")
			}
		}
	}
	if !namespace || desktops != 1 {
		t.Fatalf("expected the privileged desktop namespace and one GNOME deployment, got privileged=%t desktops=%d", namespace, desktops)
	}
}

// TestMain emulates an initially unready node without contacting any cluster.
func TestMain(m *testing.M) {
	args := os.Args[1:]
	if !slices.Contains(args, "get") && !slices.Contains(args, "apply") && !slices.Contains(args, "rollout") &&
		!slices.Contains(args, "kustomize") && !slices.Contains(args, "config") {
		os.Exit(m.Run())
	}
	dir := os.Getenv("HOME")
	for _, arg := range []string{
		"--kubeconfig=" + filepath.Join(dir, "kubeconfig"),
		"--cache-dir=" + filepath.Join(dir, "cache"),
		"--server=https://127.0.0.1:23456",
	} {
		if !slices.Contains(args, arg) {
			os.Exit(1)
		}
	}
	if os.Getenv("KUBECONFIG") != "" {
		os.Exit(1)
	}
	if split := slices.Index(args, "--"); split > 0 {
		if args[split-1] != "--server=https://127.0.0.1:23456" || !slices.Equal(args[split+1:], []string{"tool", "-s"}) {
			os.Exit(1)
		}
		os.Exit(0)
	}
	marker := filepath.Join(dir, "ready")
	if slices.Contains(args, "get") && slices.Contains(args, "nodes") {
		status := "False"
		if _, err := os.Stat(marker); err == nil {
			status = "True"
		}
		// Simulate a replacement guest arriving between two readiness probes.
		replacement := filepath.Join(dir, "replacement")
		if _, err := os.Stat(replacement); err == nil {
			if err := os.Rename(replacement, filepath.Join(dir, "kubeconfig")); err != nil {
				os.Exit(1)
			}
		}
		if err := os.WriteFile(marker, []byte(status), 0o600); err != nil {
			os.Exit(1)
		}
		fmt.Print(status)
		os.Exit(0)
	}
	if status, err := os.ReadFile(marker); err != nil || string(status) != "True" {
		os.Exit(1)
	}
	if index := slices.Index(args, "kustomize"); index >= 0 && index+1 < len(args) {
		if _, err := os.Stat(filepath.Join(args[index+1], "kustomization.yaml")); err != nil {
			os.Exit(1)
		}
		fmt.Println("kind: ConfigMap\nmetadata: {name: settings, labels: {app.kubernetes.io/name: gnome}}")
		if _, err := os.Stat(filepath.Join(dir, "no-match")); os.IsNotExist(err) {
			fmt.Println("---\nkind: Deployment\nmetadata: {name: dev-gnome, namespace: lab, labels: {app.kubernetes.io/name: gnome}}")
		}
		os.Exit(0)
	}
	if slices.Contains(args, "apply") && slices.Contains(args, "-") {
		data, err := io.ReadAll(os.Stdin)
		if err == nil && bytes.Contains(data, []byte("settings")) && bytes.Contains(data, []byte("dev-gnome")) {
			if slices.Contains(args, "--selector=desktop.alwaldend.com/application!=true") {
				fmt.Print("desktop only ")
			}
			fmt.Print("applied")
			os.Exit(0)
		}
	}
	if slices.Contains(args, "rollout") && slices.Contains(args, "deployment/dev-gnome") && slices.Contains(args, "--namespace=lab") {
		fmt.Print("available")
		os.Exit(0)
	}
	if slices.Contains(args, "set-context") && slices.Contains(args, "--current") && slices.Contains(args, "--namespace=lab") {
		if err := os.WriteFile(filepath.Join(dir, "context-updated"), nil, 0o600); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(1)
}

// TestApply exercises a nondefault forwarded port and explicit guest kubeconfig.
func TestApply(t *testing.T) {
	client, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	original := kubectlRunfile
	kubectlRunfile = client
	defer func() { kubectlRunfile = original }()
	dir := t.TempDir()
	t.Setenv("KUBECONFIG", filepath.Join(dir, "unrelated"))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	apply := func(noApps bool, out io.Writer) error {
		client, err := Connect(dir, 23456)
		if err != nil {
			return fmt.Errorf("connect to test guest: %w", err)
		}
		if err := client.Apply(ctx, manifestsRunfile, noApps, out); err != nil {
			return fmt.Errorf("deploy to test guest: %w", err)
		}
		return nil
	}
	if err := apply(false, io.Discard); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing guest session accepted: %v", err)
	}
	path := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := apply(false, io.Discard); err == nil {
		t.Fatal("accepted a public kubeconfig")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	guest, err := Connect(dir, 23456)
	if err != nil {
		t.Fatal(err)
	}
	if err := guest.Kubectl(ctx, nil, io.Discard, io.Discard, "get", "-Ashttps://example.invalid", "--", "tool", "-s"); err != nil {
		t.Fatalf("pin the server after combined flags and preserve trailing arguments: %v", err)
	}
	var result strings.Builder
	if err := apply(false, &result); err != nil {
		t.Fatal(err)
	}
	if result.String() != "appliedavailable" {
		t.Fatal("expected one apply followed by a GNOME rollout check")
	}
	if _, err := os.Stat(filepath.Join(dir, "context-updated")); err != nil {
		t.Fatal("the guest client did not select the rendered GNOME namespace")
	}
	result.Reset()
	if err := apply(true, &result); err != nil || result.String() != "desktop only appliedavailable" {
		t.Fatalf("boot without applications: %q, %v", result.String(), err)
	}
	// A ConfigMap with the desktop label is not a rollout target.
	if err := os.WriteFile(filepath.Join(dir, "no-match"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := apply(false, io.Discard); err == nil || !strings.Contains(err.Error(), "GNOME deployment") {
		t.Fatalf("expected a missing GNOME deployment, got %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "ready")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "replacement"), []byte("new guest"), 0o600); err != nil {
		t.Fatal(err)
	}
	result.Reset()
	if err := apply(false, &result); err == nil || !strings.Contains(err.Error(), "session changed") || result.Len() != 0 {
		t.Fatalf("deployment crossed guest sessions: output %q, error %v", result.String(), err)
	}
	cancel()
	if err := apply(false, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled deployment: %v", err)
	}
}
