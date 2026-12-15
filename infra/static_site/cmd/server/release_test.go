package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestIndependentReleases switches a live handler between releases without allowing cross-site reads.
func TestIndependentReleases(t *testing.T) {
	var pointer atomic.Value
	pointer.Store("")
	const root = "/com-alwaldend-static-site-content/sites/"
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /com-alwaldend-static-site-config/config.json":
			fmt.Fprint(w, `{"sites":["a.example","b.example"],"cache":{"max_bytes":2048,"max_file_bytes":1024,"max_entries":8}}`)
		case "GET " + root + "a.example/current.json":
			if pointer.Load() == "" {
				w.WriteHeader(403)
				return
			}
			fmt.Fprint(w, pointer.Load())
		case "GET " + root + "b.example/current.json":
			fmt.Fprint(w, `{"release":"v1"}`)
		case "HEAD " + root + "a.example/releases/broken/index.html":
			w.WriteHeader(404)
		case "HEAD " + root + "a.example/releases/v1/index.html", "HEAD " + root + "a.example/releases/v2/index.html", "HEAD " + root + "b.example/releases/v1/index.html":
			w.WriteHeader(200)
		case "GET " + root + "a.example/releases/v1/index.html", "GET " + root + "a.example/releases/v2/index.html", "GET " + root + "b.example/releases/v1/index.html":
			fmt.Fprint(w, strings.TrimPrefix(r.URL.Path, root))
		case "GET " + root + "a.example/releases/v1/current.json":
			w.WriteHeader(404)
			fmt.Fprint(w, "<Error><Code>NoSuchKey</Code></Error>")
		default:
			t.Errorf("unexpected storage request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	})
	ctx := t.Context()
	handler, err := store.loadSites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	check := func(url string, status int, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if w.Code != status || (body != "" && w.Body.String() != body) {
			t.Errorf("%s returned %d %q", url, w.Code, w.Body.String())
		}
	}
	if err := handler["b.example"].refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if err := handler["a.example"].refresh(ctx); err == nil {
		t.Fatal("unreadable pointer accepted")
	}
	check("https://a.example/", 503, "")
	check("https://b.example/", 200, "b.example/releases/v1/index.html")
	for _, release := range []string{"v1", "v2", "v1"} {
		pointer.Store(fmt.Sprintf(`{"release":%q}`, release))
		if err := handler["a.example"].refresh(ctx); err != nil {
			t.Fatal(err)
		}
		check("https://a.example/", 200, "a.example/releases/"+release+"/index.html")
		check("https://b.example/", 200, "b.example/releases/v1/index.html")
	}
	for _, invalid := range []string{"", `{}`, `{"release":".."}`, `{"release":"../../b.example"}`, `{"release":"broken"}`, `{"release":"v2"}{}`, strings.Repeat("x", 8192)} {
		pointer.Store(invalid)
		if err := handler["a.example"].refresh(ctx); err == nil {
			t.Error("invalid or unavailable release activated")
		}
		check("https://a.example/", 200, "a.example/releases/v1/index.html")
	}
	check("https://a.example/current.json", 404, "")
	check("https://a.example/%2e%2e/b.example/index.html", 404, "")
	check("https://unknown.example/", 421, "")
	r := httptest.NewRequest(http.MethodGet, "https://a.example/", nil)
	r.TLS.ServerName = "b.example"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 421 {
		t.Fatalf("cross-host TLS request returned %d", w.Code)
	}
	if err := handler.allowHost(ctx, "a.example"); err != nil {
		t.Fatal(err)
	}
	if err := handler.allowHost(ctx, "unknown.example"); err == nil {
		t.Fatal("issuer accepted unknown hostname")
	}
	_, secure := newServers(store, handler)
	// Reject removed names before autocert can read their old certificates from storage.
	if _, err := secure.TLSConfig.GetCertificate(&tls.ClientHelloInfo{ServerName: "unknown.example"}); err == nil {
		t.Fatal("accepted unknown TLS hostname")
	}
}

// TestReleasePolling checks that a running site recovers from a bad pointer without a restart.
func TestReleasePolling(t *testing.T) {
	var count atomic.Int32
	const root = "/com-alwaldend-static-site-content/sites/test.example/"
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET " + root + "current.json":
			if count.Add(1) == 1 {
				fmt.Fprint(w, "{}")
				return
			}
			fmt.Fprint(w, `{"release":"recovered"}`)
		case "HEAD " + root + "releases/recovered/index.html":
			w.WriteHeader(http.StatusOK)
		case "GET " + root + "releases/recovered/index.html":
			fmt.Fprint(w, "ready")
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	})
	handler := sites{"test.example": {store: store, root: "sites/test.example/"}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); handler["test.example"].watch(ctx, 10*time.Millisecond) }()
	defer func() { cancel(); <-done }()
	for {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://test.example/", nil))
		if w.Code == 200 && w.Body.String() == "ready" {
			return
		}
		if w.Code != 503 {
			t.Fatalf("unexpected response %d", w.Code)
		}
		select {
		case <-ctx.Done():
			t.Fatal("no recovery after bad release pointer")
		case <-time.After(5 * time.Millisecond):
		}
	}
}
