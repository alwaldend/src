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

// TestRender runs the pinned client offline against the same runfiles as Apply.
func TestRender(t *testing.T) {
	client, err := runfiles.Rlocation(kubectlRunfile)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := manifestRoot()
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
	decoder := yaml.NewDecoder(bytes.NewReader(rendered))
	for {
		var resource struct {
			// Kind identifies the resource type.
			Kind string `yaml:"kind"`
			// Metadata carries the Kubernetes object name.
			Metadata struct {
				// Name identifies this resource within its kind.
				Name string `yaml:"name"`
			} `yaml:"metadata"`
		}
		if err := decoder.Decode(&resource); errors.Is(err, io.EOF) {
			t.Fatal("missing desktop namespace")
		} else if err != nil {
			t.Fatal("invalid rendered Kubernetes resource")
		}
		if resource.Kind == "Namespace" && resource.Metadata.Name == "kubernetes-desktop" {
			return
		}
	}
}

// TestMain emulates an initially unready node without contacting any cluster.
func TestMain(m *testing.M) {
	args := os.Args[1:]
	if !slices.Contains(args, "get") && !slices.Contains(args, "apply") {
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
	if index := slices.Index(args, "-k"); index >= 0 && index+1 < len(args) {
		if _, err := os.Stat(filepath.Join(args[index+1], "kustomization.yaml")); err == nil {
			fmt.Print("applied")
			os.Exit(0)
		}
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
	if err := Apply(ctx, dir, 23456, io.Discard); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing guest session accepted: %v", err)
	}
	path := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(ctx, dir, 23456, io.Discard); err == nil {
		t.Fatal("accepted a public kubeconfig")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	var result strings.Builder
	if err := Apply(ctx, dir, 23456, &result); err != nil {
		t.Fatal(err)
	}
	if result.String() != "applied" {
		t.Fatal("expected a single application")
	}
	if err := os.Remove(filepath.Join(dir, "ready")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "replacement"), []byte("new guest"), 0o600); err != nil {
		t.Fatal(err)
	}
	result.Reset()
	if err := Apply(ctx, dir, 23456, &result); err == nil || !strings.Contains(err.Error(), "session changed") || result.Len() != 0 {
		t.Fatalf("deployment crossed guest sessions: output %q, error %v", result.String(), err)
	}
	cancel()
	if err := Apply(ctx, dir, 23456, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled deployment: %v", err)
	}
}
