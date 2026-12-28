package main

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/klauspost/compress/zstd"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/websocket"
)

// extractLayer reads the actual Bazel worker payload without a container runtime.
func extractLayer(t *testing.T, root, name string) {
	t.Helper()
	path, err := runfiles.Rlocation(os.Getenv(name))
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder, err := zstd.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	r := tar.NewReader(decoder)
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		rel := strings.TrimPrefix(h.Name, "./")
		if !filepath.IsLocal(rel) || strings.HasSuffix(rel, ".safetensors") {
			t.Fatalf("unexpected asset %q", rel)
		}
		file := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		dst, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, h.FileInfo().Mode())
		if err != nil {
			t.Fatal(err)
		}
		_, copyErr := io.Copy(dst, r)
		if err := dst.Close(); err != nil {
			t.Fatal(err)
		}
		if copyErr != nil {
			t.Fatal(copyErr)
		}
	}
}

// TestProfiles materializes the published inputs for every profile with no downloads.
func TestProfiles(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"CATALOG", "PACKAGES", "AUXILIARY"} {
		extractLayer(t, root, name)
	}
	assets := filepath.Join(root, "opt/imagegen")
	cfg, err := readCatalog(assets)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Profiles) < 18 {
		t.Fatal("missing model profiles")
	}
	for _, selection := range []boot{
		{Profile: "unknown"},
		{Profile: "flux"},
		{Profile: "noobai", Token: "unexpected"},
	} {
		err = run(t.Context(), selection, cfg, assets)
		if err == nil || !strings.Contains(err.Error(), "credential") {
			t.Fatalf("invalid startup reached workspace preparation for %s: %v", selection.Profile, err)
		}
	}
	receipt := map[string]int{}
	for name, definition := range cfg.Profiles {
		p := definition.Installation
		t.Run(name, func(t *testing.T) {
			port := slices.Index(p.Args, "--port")
			if port < 0 || port+1 >= len(p.Args) || p.Args[port+1] != fmt.Sprint(cfg.Port) || slices.Contains(p.Args[port+1:], "--port") {
				t.Fatalf("backend port differs from proxy target: %v", p.Args)
			}
			work := t.TempDir()
			if err := stage(assets, work, p); err != nil {
				t.Fatal(err)
			}
			for _, node := range p.Nodes {
				requireFile(t, filepath.Join(work, "custom_nodes", node, "__init__.py"))
			}
			requireFile(t, filepath.Join(work, "custom_nodes/prompt_sequence/web/index.js"))
			if slices.Contains(p.Nodes, "RES4LYF") {
				requireFile(t, filepath.Join(assets, "python/matplotlib/__init__.py"))
			}
			if name == "noobai" {
				requireFile(t, filepath.Join(work, "custom_nodes/danbooru_tag_search/tags.csv"))
				requireFile(t, filepath.Join(work, "user/default/workflows/tag-search-danbooru.app.json"))
				requireFile(t, filepath.Join(work, "user/default/workflows/txt2img-noobai.app.json"))
				if !slices.Contains(p.Nodes, "ComfyUI_IPAdapter_plus") {
					t.Fatal("missing IP adapter")
				}
			}
			if name == "noobai" || name == "qwen" {
				if info, err := os.Stat(filepath.Join(assets, "Video2X.AppImage")); err != nil || info.Mode()&0o111 == 0 {
					t.Fatal("missing executable RIFE tool")
				}
			}
			if (name == "qwen-image-2-1-omni") != slices.Contains(p.Args, "--use-pytorch-cross-attention") {
				t.Fatal("wrong attention backend")
			}
			poses, _ := filepath.Glob(filepath.Join(work, "input/openposes_*.png"))
			want := 0
			if name == "anima" || name == "moss-image" || name == "moss-image-heal" {
				want = 46
			}
			if len(poses) != want {
				t.Fatalf("found %d poses, want %d", len(poses), want)
			}
			for _, pose := range poses {
				requireFile(t, filepath.Join(work, "input/openposes", strings.TrimSuffix(strings.TrimPrefix(filepath.Base(pose), "openposes_"), ".png")+".json"))
			}
			for _, asset := range p.Models {
				if err := asset.validate(); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(asset.Path, "NoobAI-XL") && !strings.HasPrefix(asset.Path, "models/checkpoints/") {
					t.Fatal(asset.Path)
				}
			}
			paths, _ := filepath.Glob(filepath.Join(work, "user/default/workflows/*.json"))
			if len(paths) == 0 || len(paths) != len(p.Workflows) {
				t.Fatalf("incomplete workflow library (%d)", len(paths))
			}
			for _, path := range paths {
				b, err := os.ReadFile(path)
				if err != nil || !json.Valid(b) {
					t.Fatalf("invalid workflow %s", path)
				}
			}
			if err := os.WriteFile(paths[0], []byte("edited"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := stage(assets, work, p); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(paths[0]); string(b) != "edited" {
				t.Fatal("restart overwrote user workflow")
			}
			receipt[name] = len(paths)
		})
	}
	if dir := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); dir != "" {
		data, err := json.MarshalIndent(receipt, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "profiles.json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// requireFile guards against dangling symlinks and empty packaged assets.
func requireFile(t *testing.T, path string) {
	t.Helper()
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		t.Fatalf("missing asset %s: %v", path, err)
	}
}

// TestSeedRetry limits a child process to a partial write, then retries on restart.
func TestSeedRetry(t *testing.T) {
	if os.Getenv("COMFYUI_LIMIT_SEED") == "1" {
		signal.Ignore(syscall.SIGXFSZ)
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1, Max: 1}); err != nil {
			t.Fatal(err)
		}
		if err := seed("source", "work/workflow.json"); !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("want file size limit error, got %v", err)
		}
		return
	}

	root := t.TempDir()
	source := filepath.Join(root, "source")
	dest := filepath.Join(root, "work/workflow.json")
	const workflow = `{"nodes":[]}`
	if err := os.WriteFile(source, []byte(workflow), 0o600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestSeedRetry$")
	cmd.Dir = root
	cmd.Env = []string{"COMFYUI_LIMIT_SEED=1"}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("limit seed write: %v: %s", err, output)
	}
	if files, err := os.ReadDir(filepath.Dir(dest)); err != nil || len(files) != 0 {
		t.Fatalf("failed seed left files %v: %v", files, err)
	}
	if err := seed(source, dest); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(dest); err != nil || string(data) != workflow {
		t.Fatalf("retry installed %q: %v", data, err)
	}
}

// TestDownload checks redirect isolation and atomic integrity failures with a private test CA.
func TestDownload(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			if r.Header.Get("Authorization") != "" {
				t.Error("credential followed redirect")
			}
			fmt.Fprint(w, "weights")
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("missing publisher authorization")
		}
		http.Redirect(w, r, "/file", http.StatusFound)
	}))
	defer server.Close()
	client := server.Client()
	client.CheckRedirect = redirect
	root := t.TempDir()
	m := model{URL: server.URL + "/start", Path: "models/checkpoints/example.safetensors", SHA256: strings.Repeat("0", 64)}
	if err := download(context.Background(), client, root, m, "fixture"); err == nil {
		t.Fatal("accepted corrupt weights")
	}
	path := filepath.Join(root, m.Path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("partial download became visible")
	}
	m.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("weights")))
	if err := download(context.Background(), client, root, m, "fixture"); err != nil {
		t.Fatal(err)
	}
	requireFile(t, path)
	server.Close()
	if err := download(t.Context(), client, root, m, "fixture"); err != nil {
		t.Fatalf("could not reuse verified weights offline: %v", err)
	}
	if err := os.WriteFile(path, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := download(t.Context(), client, root, m, "fixture"); err == nil {
		t.Fatal("reused damaged weights")
	}
	if m.validate() == nil {
		t.Fatal("accepted an unapproved publisher")
	}
}

// TestApplicationEnvironment keeps provider credentials out of custom nodes.
func TestServeCancellation(t *testing.T) {
	for _, cause := range []error{context.Canceled, errors.New("sshd stopped")} {
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(cause)
		if err := serve(ctx, "", "", 18188, installation{}); !errors.Is(err, cause) {
			t.Fatalf("serve lost cancellation cause %v: %v", cause, err)
		}
	}
}

func TestApplicationEnvironment(t *testing.T) {
	t.Setenv("CONTAINER_API_KEY", "private")
	t.Setenv("HF_TOKEN", "private")
	t.Setenv("NVIDIA_VISIBLE_DEVICES", "all")
	env := applicationEnvironment()
	if slices.Contains(env, "CONTAINER_API_KEY=private") || slices.Contains(env, "HF_TOKEN=private") || !slices.Contains(env, "NVIDIA_VISIBLE_DEVICES=all") {
		t.Fatal("incorrect runtime credential or GPU environment")
	}
}

// TestProxy runs the packaged Traefik binary against an isolated TLS client and backend.
func TestProxy(t *testing.T) {
	root := t.TempDir()
	extractLayer(t, root, "TRAEFIK")
	bin := filepath.Join(root, "usr/local/bin")
	requireFile(t, filepath.Join(bin, "traefik"))
	t.Setenv("PATH", bin)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("forwarded login")
		}
		if r.URL.Path == "/ws" {
			websocket.Handler(func(ws *websocket.Conn) {
				if err := websocket.Message.Send(ws, "ready"); err != nil {
					t.Error(err)
				}
			}).ServeHTTP(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer backend.Close()
	fixture := httptest.NewTLSServer(http.NotFoundHandler())
	client := fixture.Client()
	client.Timeout = 2 * time.Second
	pair := fixture.TLS.Certificates[0]
	fixture.Close()
	key, err := x509.MarshalPKCS8PrivateKey(pair.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	dynamic := filepath.Join(root, "etc/traefik/dynamic")
	bundle := map[string]string{
		"login":       "test:" + string(hash),
		"certificate": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]})),
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})),
	}
	bundle["issuing_ca"] = bundle["certificate"]
	bundle["token"] = "fixture-model-access"
	deliver := func() error {
		payload, err := json.Marshal(bundle)
		if err != nil {
			t.Fatal(err)
		}
		return installTLS(strings.NewReader(string(payload)), dynamic, backend.URL)
	}
	if err := deliver(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dynamic, "comfyui.yaml")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("proxy credentials were not private")
	}
	tokenPath := filepath.Join(root, "etc/traefik/model-token")
	if info, err := os.Stat(tokenPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("model credential was not installed privately")
	}
	if data, err := os.ReadFile(path); err != nil || strings.Contains(string(data), bundle["token"]) {
		t.Fatal("model credential reached the proxy")
	}
	ctxToken, stopToken := context.WithTimeout(t.Context(), 2*time.Second)
	defer stopToken()
	if token, err := modelToken(ctxToken, dynamic); err != nil || token != bundle["token"] {
		t.Fatal("gated worker could not read its credential")
	}
	validKey := bundle["private_key"]
	bundle["private_key"] = "truncated"
	if err := deliver(); err == nil {
		t.Fatal("accepted invalid replacement")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	done := make(chan error, 1)
	go func() {
		defer close(done)
		done <- runTraefik(ctx, address, dynamic)
	}()
	defer func() { cancel(); <-done }()
	endpoint := "https://" + address + "/system_stats"
	for {
		resp, err := client.Get(endpoint)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("unauthenticated status %d", resp.StatusCode)
			}
			break
		}
		select {
		case cause := <-done:
			t.Fatalf("Traefik exited: %v", cause)
		case <-ctx.Done():
			t.Fatal(err)
		case <-time.After(100 * time.Millisecond):
		}
	}
	for password, want := range map[string]int{"invalid": http.StatusUnauthorized, "fixture": http.StatusNoContent} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.SetBasicAuth("test", password)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("got status %d, want %d", resp.StatusCode, want)
		}
	}
	cfg, err := websocket.NewConfig("wss://"+address+"/ws", "https://"+address)
	if err != nil {
		t.Fatal(err)
	}
	cfg.TlsConfig = client.Transport.(*http.Transport).TLSClientConfig.Clone()
	if ws, err := cfg.DialContext(ctx); err == nil {
		ws.Close()
		t.Fatal("allowed unauthenticated WebSocket")
	}
	credentials := &http.Request{Header: cfg.Header}
	credentials.SetBasicAuth("test", "fixture")
	ws, err := cfg.DialContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if err := ws.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var message string
	if err := websocket.Message.Receive(ws, &message); err != nil || message != "ready" {
		t.Fatalf("failed to receive ComfyUI event: %q, %v", message, err)
	}
	// Deliver a new verifier while the same Traefik process is serving requests.
	bundle["private_key"] = validKey
	bundle["login"] = "renewed:" + string(hash)
	if err := deliver(); err != nil {
		t.Fatal(err)
	}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.SetBasicAuth("renewed", "fixture")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusNoContent {
			break
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unexpected status during reload: %d", resp.StatusCode)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestReadiness distinguishes a running server from a fully loaded profile.
func TestReadiness(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/object_info" {
			t.Errorf("queried %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"ImagegenPromptSequence":{}}`)
	}))
	defer server.Close()
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded(context.Background(), target, []string{"ImagegenPromptSequence"}) || loaded(context.Background(), target, []string{"ImagegenPromptSequence", "AnimaControlApply"}) {
		t.Fatal("incorrect node readiness")
	}
}
