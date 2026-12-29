package main

import (
	"context"
	"crypto/tls"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"text/template"
	"time"

	"git.alwaldend.com/alwaldend/src/infra/images/worker"
)

// boot combines the requested profile with any separately delivered model credential.
type boot struct {
	// Profile selects a fixed installation from the image.
	Profile string
	// Token is supplied only for gated model downloads.
	Token string
}

// dynamic is shared by the SSH installer and the long-running Traefik process.
const dynamic = "/etc/traefik/dynamic"

// proxyConfig is rendered privately with the Alwaldend IP certificate and bcrypt login.
//
//go:embed traefik.yaml.tmpl
var proxyConfig string

// bcryptLogin rejects missing, malformed and plaintext credentials before publishing a proxy configuration.
var bcryptLogin = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}:\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]{53}$`)

// main keeps credentials out of argv and the application environment.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	const assets = "/opt/imagegen"
	var err error
	if len(os.Args) == 2 && os.Args[1] == "install-tls" {
		var cfg catalog
		cfg, err = readCatalog(assets)
		if err == nil {
			err = installTLS(os.Stdin, dynamic, fmt.Sprintf("http://127.0.0.1:%d", cfg.Port))
		}
	} else {
		err = start(ctx, assets)
	}
	stop()
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// start brings up account access before waiting for a gated model credential.
func start(ctx context.Context, assets string) error {
	b := boot{Profile: os.Getenv("IMAGEGEN_PROFILE")}
	cfg, err := readCatalog(assets)
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}
	profile, ok := cfg.Profiles[b.Profile]
	if !ok {
		return errors.New("unknown or missing worker profile")
	}
	key, err := worker.AccountKey()
	if err != nil {
		return err
	}
	rental, stop, err := worker.StartSSH(ctx, key, cfg.Port)
	if err != nil {
		return err
	}
	defer stop()
	if profile.Installation.Gated {
		b.Token, err = modelToken(rental, dynamic)
		if err != nil {
			return err
		}
	}
	return run(rental, b, cfg, assets)
}

// modelToken reads only the private file installed over verified SSH.
func modelToken(ctx context.Context, directory string) (string, error) {
	for {
		data, err := os.ReadFile(filepath.Join(filepath.Dir(directory), "model-token"))
		if err == nil {
			return strings.TrimSpace(string(data)), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read model credential: %w", err)
		}
		select {
		case <-ctx.Done():
			return "", context.Cause(ctx)
		case <-time.After(time.Second):
		}
	}
}

// run validates the selection before preparing local assets and weights.
func run(ctx context.Context, b boot, cfg catalog, assets string) error {
	definition, ok := cfg.Profiles[b.Profile]
	p := definition.Installation
	if !ok || len(p.Args) == 0 || p.Gated != (strings.TrimSpace(b.Token) != "") {
		return errors.New("unknown profile or incorrect model credential")
	}
	for _, m := range p.Models {
		if err := m.validate(); err != nil {
			return fmt.Errorf("validate download: %w", err)
		}
	}
	work := filepath.Join(cfg.Workspace, "ComfyUI")
	if err := stage(assets, work, p); err != nil {
		return fmt.Errorf("prepare ComfyUI: %w", err)
	}
	if p.Interpolation {
		probeCtx, stop := context.WithTimeout(ctx, time.Minute)
		defer stop()
		probe := exec.CommandContext(probeCtx, filepath.Join(assets, "Video2X.AppImage"), "--appimage-extract-and-run", "--list-devices")
		probe.Env = applicationEnvironment()
		if err := probe.Run(); err != nil {
			return fmt.Errorf("check Vulkan interpolation: %w", err)
		}
	}
	client := &http.Client{Timeout: 45 * time.Minute, CheckRedirect: redirect}
	for _, m := range p.Models {
		fmt.Fprintln(os.Stderr, "Preparing", m.Path)
		if err := download(ctx, client, work, m, b.Token); err != nil {
			return fmt.Errorf("prepare %s: %w", m.Path, err)
		}
	}
	b.Token = ""
	if err := serve(ctx, assets, work, cfg.Port, p); err != nil {
		return fmt.Errorf("serve ComfyUI: %w", err)
	}
	return nil
}

// applicationEnvironment keeps provider credentials out of node processes.
func applicationEnvironment() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		switch name {
		case "CONTAINER_API_KEY", "VAST_API_KEY", "HF_TOKEN", "HUGGING_FACE_HUB_TOKEN", "VAULT_TOKEN":
			return true
		}
		return false
	})
}

// serve reaps the local application on cancellation or listener failure.
func serve(parent context.Context, assets, work string, port int, p installation) (result error) {
	// CommandContext reports context.Canceled even when the SSH daemon failed.
	defer func() {
		if cause := context.Cause(parent); cause != nil {
			result = fmt.Errorf("shutdown: %w", cause)
		}
	}()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	args := append([]string{"main.py", "--base-directory", work}, p.Args...)
	cmd := exec.CommandContext(ctx, "/usr/bin/python3", args...)
	cmd.Dir = "/opt/ComfyUI"
	cmd.Env = append(applicationEnvironment(), "WORKSPACE="+filepath.Dir(work))
	if p.Python {
		cmd.Env = append(cmd.Env, "PYTHONPATH="+filepath.Join(assets, "python"))
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start backend: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait(); cancel() }()
	target := &url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", port)}
	err := listen(ctx, target, p.Required)
	cancel()
	childErr := <-done
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("HTTPS service: %w", err)
	}
	if childErr != nil {
		return fmt.Errorf("backend stopped: %w", childErr)
	}
	return errors.New("backend exited unexpectedly")
}

// listen keeps the public port closed until every required custom node has loaded.
func listen(ctx context.Context, target *url.URL, required []string) error {
	ready, stop := context.WithTimeout(ctx, 5*time.Minute)
	defer stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ready.Done():
			return fmt.Errorf("wait for ComfyUI: %w", ready.Err())
		case <-tick.C:
			if loaded(ready, target, required) {
				return runTraefik(ctx, ":7860", dynamic)
			}
		}
	}
}

// loaded checks node registration without reading jobs, prompts or history.
func loaded(ctx context.Context, target *url.URL, required []string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.JoinPath("object_info").String(), nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var nodes map[string]json.RawMessage
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&nodes) != nil {
		return false
	}
	for _, name := range required {
		if nodes[name] == nil {
			return false
		}
	}
	return true
}

// installTLS receives a single private JSON document from the verified SSH channel.
// Traefik watches the directory, so an interrupted renewal must leave the old file intact.
func installTLS(input io.Reader, directory, backend string) error {
	var bundle struct {
		// Certificate is the rental's IP leaf.
		Certificate string `json:"certificate"`
		// IssuingCA is the Alwaldend server intermediate.
		IssuingCA string `json:"issuing_ca"`
		// PrivateKey matches the leaf and never enters the image or startup script.
		PrivateKey string `json:"private_key"`
		// Login is an htpasswd entry with a bcrypt hash.
		Login string `json:"login"`
		// Token authorizes gated downloads and never enters the proxy configuration.
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(input, 65536)).Decode(&bundle); err != nil || !bcryptLogin.MatchString(bundle.Login) || bundle.IssuingCA == "" {
		return errors.New("invalid TLS bundle")
	}
	chain := bundle.Certificate + "\n" + bundle.IssuingCA
	if _, err := tls.X509KeyPair([]byte(chain), []byte(bundle.PrivateKey)); err != nil {
		return errors.New("invalid rental certificate or key")
	}
	config, err := template.New("traefik").Parse(proxyConfig)
	if err != nil {
		return fmt.Errorf("parse Traefik configuration: %w", err)
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("prepare Traefik directory: %w", err)
	}
	if bundle.Token != "" {
		err := writePrivate(filepath.Dir(directory), "model-token", func(dst io.Writer) error {
			_, err := io.WriteString(dst, bundle.Token)
			return err
		})
		if err != nil {
			return fmt.Errorf("install model credential: %w", err)
		}
	}
	settings := map[string]string{"Backend": backend, "Login": bundle.Login, "Cert": chain, "Key": bundle.PrivateKey}
	return writePrivate(directory, "comfyui.yaml", func(dst io.Writer) error {
		return config.Execute(dst, settings)
	})
}

// writePrivate makes complete, mode-0600 credentials visible in one rename.
func writePrivate(directory, name string, write func(io.Writer) error) error {
	file, err := os.CreateTemp(directory, ".incoming-*")
	if err != nil {
		return fmt.Errorf("create private file: %w", err)
	}
	defer os.Remove(file.Name())
	if err := errors.Join(write(file), file.Close()); err != nil {
		return fmt.Errorf("write private file: %w", err)
	}
	if err := os.Rename(file.Name(), filepath.Join(directory, name)); err != nil {
		return fmt.Errorf("install private file: %w", err)
	}
	return nil
}

// runTraefik waits for verified SSH delivery and watches for atomic renewals.
func runTraefik(ctx context.Context, address, directory string) error {
	for {
		_, err := os.Stat(filepath.Join(directory, "comfyui.yaml"))
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check Traefik configuration: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for certificate: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
	cmd := exec.CommandContext(ctx, "traefik",
		"--entrypoints.https.address="+address,
		"--entrypoints.https.transport.respondingtimeouts.readtimeout=0",
		"--providers.file.directory="+directory, "--providers.file.watch=true",
		"--global.checknewversion=false", "--global.sendanonymoususage=false")
	cmd.Env = applicationEnvironment()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return fmt.Errorf("stop Traefik: %w", ctx.Err())
	}
	if err != nil {
		return fmt.Errorf("run Traefik: %w", err)
	}
	return errors.New("Traefik exited unexpectedly")
}
