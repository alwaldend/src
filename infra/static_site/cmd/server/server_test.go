package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"golang.org/x/crypto/acme/autocert"
)

// fixture requires IMDSv2 and signed storage requests, even with other credentials in the environment.
func fixture(t *testing.T, handler http.HandlerFunc) *storage {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "unused")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "unused")
	var n atomic.Int32
	metadata := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" && r.URL.Path == "/latest/api/token" && r.Header.Get("X-Aws-Ec2-Metadata-Token-Ttl-Seconds") != "" {
			w.Header().Set("X-Aws-Ec2-Metadata-Token-Ttl-Seconds", "21600")
			fmt.Fprint(w, "fixture-token")
			return
		}
		if r.Header.Get("X-Aws-Ec2-Metadata-Token") != "fixture-token" {
			t.Error("missing IMDSv2 token")
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/latest/meta-data/iam/security-credentials/":
			fmt.Fprintln(w, "guest")
		case "/latest/meta-data/iam/security-credentials/guest":
			fmt.Fprintf(w, `{"Code":"Success","AccessKeyId":"guest%d","SecretAccessKey":"test","Token":"session","Expiration":%q}`, n.Add(1), time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
		default:
			t.Errorf("unknown metadata path %q", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(metadata.Close)
	objects := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, fmt.Sprintf("AWS4-HMAC-SHA256 Credential=guest%d/", n.Load())) || !strings.Contains(auth, "/ru-central1/s3/aws4_request") || r.Header.Get("X-Amz-Security-Token") != "session" {
			t.Error("expected signed request with the current guest session")
		}
		handler(w, r)
	}))
	t.Cleanup(objects.Close)
	return newStorage(metadata.URL, objects.URL)
}

// TestPublishedConfig exercises the actual publisher input with the guest startup loader.
func TestPublishedConfig(t *testing.T) {
	path, err := runfiles.Rlocation(os.Getenv("SITE_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/com-alwaldend-static-site-config/config.json" {
			t.Errorf("unexpected config request %s", r.URL.Path)
		}
		if _, err := w.Write(config); err != nil {
			t.Error(err)
		}
	})
	if _, err := store.loadSites(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// TestServer exercises boot, credential refresh, public files and failures without real storage.
func TestServer(t *testing.T) {
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /com-alwaldend-static-site-config/config.json":
			fmt.Fprint(w, `{"sites":["example.org"]}`)
		case "GET /com-alwaldend-static-site-content/sites/example.org/current.json":
			fmt.Fprint(w, `{"release":"v1"}`)
		case "HEAD /com-alwaldend-static-site-content/sites/example.org/releases/v1/index.html":
			w.WriteHeader(http.StatusOK)
		case "GET /com-alwaldend-static-site-content/sites/example.org/releases/v1/index.html", "GET /com-alwaldend-static-site-content/sites/example.org/releases/v1/docs/index.html":
			if !strings.Contains(r.Header.Get("Authorization"), "Credential=guest2/") {
				t.Error("credentials were not refreshed")
			}
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Cache-Control", "max-age=123")
			fmt.Fprint(w, "site")
		case "HEAD /com-alwaldend-static-site-content/sites/example.org/releases/v1/logo.svg":
			w.Header().Set("Content-Length", "42")
		case "HEAD /com-alwaldend-static-site-content/sites/example.org/releases/v1/missing":
			w.WriteHeader(404)
		case "GET /com-alwaldend-static-site-content/sites/example.org/releases/v1/missing":
			w.WriteHeader(404)
			fmt.Fprint(w, "<Error><Code>NoSuchKey</Code></Error>")
		case "GET /com-alwaldend-static-site-content/sites/example.org/releases/v1/private":
			w.WriteHeader(403)
			fmt.Fprint(w, "<Error><Code>AccessDenied</Code><Message>private error</Message></Error>")
		default:
			t.Errorf("unexpected storage request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	})
	handler, err := store.loadSites(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	store.credentials.Invalidate()
	if err := handler["example.org"].refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, url string
		status      int
	}{
		{"GET", "https://example.org/", 200},
		{"GET", "https://example.org/docs/?ignored=yes", 200},
		{"HEAD", "https://example.org/logo.svg", 200},
		{"GET", "https://example.org/missing", 404},
		{"HEAD", "https://example.org/missing", 404},
		{"GET", "https://example.org/private", 502},
		{"GET", "https://example.org/%2e%2e/state", 404},
		{"GET", "https://other.example/", 421},
		{"GET", "http://other.example/", 421},
		{"PUT", "https://example.org/index.html", 405},
	} {
		r := httptest.NewRequest(tc.method, tc.url, nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status || strings.Contains(w.Body.String(), "private error") {
			t.Errorf("%s %s = %d, %q", tc.method, tc.url, w.Code, w.Body.String())
		}
		if tc.status == 200 && tc.method == "GET" && (w.Body.String() != "site" || w.Header().Get("Content-Type") != "text/html" || w.Header().Get("Cache-Control") != "max-age=123") {
			t.Errorf("bad object response: %v %q", w.Header(), w.Body.String())
		}
		if tc.status == 200 && tc.method == "HEAD" && (w.Body.Len() != 0 || w.Header().Get("Content-Length") != "42") {
			t.Errorf("bad HEAD response: %v", w)
		}
	}
}

// TestRedirectHTTPS preserves escaped paths and queries using a configured hostname.
func TestRedirectHTTPS(t *testing.T) {
	const path = "/docs/a%2Fb/?q=two%20words&n=2"
	response := httptest.NewRecorder()
	sites{"example.org": {}}.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://EXAMPLE.ORG:80"+path, nil))
	if response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != "https://example.org"+path {
		t.Errorf("redirect = %d %q", response.Code, response.Header().Get("Location"))
	}
}

// TestIMDSv2Required rejects a metadata server that offers only tokenless access.
func TestIMDSv2Required(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "PUT" || r.URL.Path != "/latest/api/token" {
			t.Errorf("unexpected fallback to %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	if _, err := newStorage(server.URL, server.URL).loadSites(t.Context()); err == nil || requests.Load() == 0 {
		t.Error("configuration must require an IMDSv2 session")
	}
}

// TestConfigRejectsInvalidData keeps untrusted configuration out of the TLS policy.
func TestConfigRejectsInvalidData(t *testing.T) {
	for _, data := range []string{
		`{}`,
		`{"sites":[]}`,
		`{"sites":["a.org"],"cache":{}}`,
		`{"sites":["a.org"],"cache":{"max_bytes":10,"max_file_bytes":11,"max_entries":3}}`,
		`{"sites":["a.org"],"cache":{"max_bytes":10,"max_file_bytes":1,"max_entries":-1}}`,
		`{"sites":["a.org"],"cache":{"max_bytes":10,"max_entries":5}}`,
		`{"sites":["*.test.org"]}`,
		`{"sites":["example.org","localhost"]}`,
		`{"sites":["a.org","a.org"]}`,
		`{"sites":["a.org:80"]}`,
		`{"sites":["a.org"],"bucket":"other"}`,
		`{"sites":["a.org"]}{}`,
		`{"sites":["a.org"]}` + strings.Repeat(" ", 1<<16),
	} {
		store := fixture(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, data) })
		if _, err := store.loadSites(t.Context()); err == nil {
			t.Errorf("accepted invalid config of length %d", len(data))
		}
	}
}

// TestCache verifies ACME state can survive guest restarts and distinguishes absence from denied access.
func TestCache(t *testing.T) {
	var saved atomic.Value
	saved.Store("")
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/com-alwaldend-static-site-state/acme/denied" {
			w.WriteHeader(403)
			fmt.Fprint(w, "<Error><Code>AccessDenied</Code></Error>")
			return
		}
		if r.URL.Path != "/com-alwaldend-static-site-state/acme/site" {
			t.Errorf("unexpected state path %s", r.URL.Path)
			w.WriteHeader(400)
			return
		}
		switch r.Method {
		case "PUT":
			b, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			saved.Store(string(b))
		case "GET":
			if saved.Load() == "" {
				w.WriteHeader(404)
				fmt.Fprint(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			fmt.Fprint(w, saved.Load())
		case "DELETE":
			saved.Store("")
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	ctx := t.Context()
	if err := store.Put(ctx, "site", []byte("cert")); err != nil {
		t.Fatal(err)
	}
	if b, err := store.Get(ctx, "site"); err != nil || string(b) != "cert" {
		t.Fatalf("read state: %q, %v", b, err)
	}
	if err := store.Delete(ctx, "site"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, "site"); !errors.Is(err, autocert.ErrCacheMiss) {
		t.Fatalf("cache miss: %v", err)
	}
	if _, err := store.Get(ctx, "denied"); err == nil || errors.Is(err, autocert.ErrCacheMiss) {
		t.Errorf("lost storage error: %v", err)
	}
}
