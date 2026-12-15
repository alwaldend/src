package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// cacheFixture reads the startup document and assigns a release to each test site.
func cacheFixture(t *testing.T, limits string, objects http.HandlerFunc) sites {
	t.Helper()
	store := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/com-alwaldend-static-site-config/config.json" {
			config := `{"sites":["a.example","b.example"]`
			if limits != "" {
				config += `,"cache":` + limits
			}
			fmt.Fprint(w, config+"}")
			return
		}
		objects(w, r)
	})
	handler, err := store.loadSites(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range handler {
		prefix := site.root + "releases/v1/"
		site.active.Store(&prefix)
	}
	return handler
}

// TestFileCache checks origin reads, public headers and the cases that must bypass reuse.
func TestFileCache(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy string
		size   int
		status int
		reads  int32
	}{
		{"small", "public, max-age=60", 8, 200, 1},
		{"large", "", 9, 200, 2},
		{"private", "private, max-age=60", 8, 200, 2},
		{"no-store", "public, No-Store", 8, 200, 2},
		{"missing", "", 0, 404, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads atomic.Int32
			body := strings.Repeat("x", tc.size)
			handler := cacheFixture(t, `{"max_bytes":64,"max_file_bytes":8,"max_entries":4}`, func(w http.ResponseWriter, r *http.Request) {
				reads.Add(1)
				if tc.status == 404 {
					w.WriteHeader(404)
					fmt.Fprint(w, "<Error><Code>NoSuchKey</Code></Error>")
					return
				}
				w.Header().Set("Content-Type", "text/css")
				w.Header().Set("Content-Length", fmt.Sprint(len(body)))
				w.Header().Set("Cache-Control", tc.policy)
				fmt.Fprint(w, body)
			})
			get := func(method string) {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest(method, "https://a.example/styles.css", nil))
				if w.Code != tc.status {
					t.Errorf("%s returned %d", method, w.Code)
				}
				if tc.status != 200 {
					return
				}
				if w.Header().Get("Content-Type") != "text/css" || w.Header().Get("Content-Length") != fmt.Sprint(tc.size) || w.Header().Get("Cache-Control") != tc.policy {
					t.Errorf("wrong headers: %v", w.Header())
				}
				if (method == "GET" && w.Body.String() != body) || (method == "HEAD" && w.Body.Len() != 0) {
					t.Errorf("wrong %s body length %d", method, w.Body.Len())
				}
			}
			get("GET")
			get("GET")
			if tc.reads == 1 {
				var wg sync.WaitGroup
				for range 8 {
					wg.Go(func() { get("HEAD"); get("GET") })
				}
				wg.Wait()
			}
			if reads.Load() != tc.reads {
				t.Errorf("got %d storage reads, want %d", reads.Load(), tc.reads)
			}
		})
	}
}

// TestTruncatedFile verifies a failed stream cannot poison subsequent reads.
func TestTruncatedFile(t *testing.T) {
	var reads atomic.Int32
	handler := cacheFixture(t, `{"max_bytes":64,"max_file_bytes":8,"max_entries":4}`, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "5")
		if reads.Add(1) == 1 {
			fmt.Fprint(w, "bad")
			return
		}
		fmt.Fprint(w, "valid")
	})
	get := func() string {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://a.example/", nil))
		return w.Body.String()
	}
	func() {
		defer func() {
			if err := recover(); err != http.ErrAbortHandler {
				t.Fatalf("expected stream abort, got %v", err)
			}
		}()
		get()
	}()
	if get() != "valid" || get() != "valid" || reads.Load() != 2 {
		t.Fatal("expected a fresh complete response followed by a cache hit")
	}
}

// TestEviction checks each configured bound across sites and a disabled cache.
func TestEviction(t *testing.T) {
	for _, tc := range []struct {
		name, limits string
		reads        int32
	}{
		{"bytes", `{"max_bytes":4,"max_file_bytes":2,"max_entries":10}`, 4},
		{"entries", `{"max_bytes":10,"max_file_bytes":2,"max_entries":2}`, 4},
		{"room", `{"max_bytes":6,"max_file_bytes":2,"max_entries":3}`, 3},
		{"disabled", "", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads atomic.Int32
			handler := cacheFixture(t, tc.limits, func(w http.ResponseWriter, r *http.Request) {
				reads.Add(1)
				fmt.Fprint(w, "ab")
			})
			// Touch a before adding c. A two-entry cache must evict b.
			for _, url := range []string{"a.example/a", "b.example/b", "a.example/a", "a.example/c", "a.example/a", "b.example/b"} {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+url, nil))
				if w.Code != 200 || w.Body.String() != "ab" {
					t.Fatal("missing cached object")
				}
			}
			if reads.Load() != tc.reads {
				t.Errorf("got %d reads, want %d", reads.Load(), tc.reads)
			}
		})
	}
}
