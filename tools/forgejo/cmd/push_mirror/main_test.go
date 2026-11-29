package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestExistingHTTPSMirrorIsAdopted(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/repos/alwaldend/other-source/push_mirrors" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`[{"remote_name":"remote_mirror_a-b_c","remote_address":"https://gitlab.com/alwaldend/other-destination.git","interval":"8h0m0s","sync_on_commit":true,"branch_filter":"main,releases/*"}]`))
	}))
	defer server.Close()
	config := mirrorConfig{host: server.URL, repository: "alwaldend/other-source", target: "alwaldend/other-destination", forge: "gitlab", apiToken: "dummy", branchFilter: "main,releases/*"}
	if err := config.reconcile(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
}

// TestRemoveHTTPSMirror checks exact destination selection and retry after removal.
func TestRemoveHTTPSMirror(t *testing.T) {
	const inventoryPath = "/api/v1/repos/alwaldend/source/push_mirrors"
	const otherMirror = `{"remote_name":"remote_mirror_other","remote_address":"https://github.com/alwaldend/source.git","interval":"8h0m0s","sync_on_commit":true}`
	const selectedMirror = `{"remote_name":"remote_mirror_selected","remote_address":"https://gitlab.com/alwaldend/destination.git","interval":"8h0m0s","sync_on_commit":true}`
	var removed atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == inventoryPath:
			inventory := otherMirror
			if !removed.Load() {
				inventory += "," + selectedMirror
			}
			_, _ = w.Write([]byte("[" + inventory + "]"))
		case r.Method == http.MethodDelete && r.URL.Path == inventoryPath+"/remote_mirror_selected":
			if removed.Swap(true) {
				t.Error("mirror was deleted twice")
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	config := mirrorConfig{
		host: server.URL, repository: "alwaldend/source", target: "alwaldend/destination",
		forge: "gitlab", apiToken: "dummy", remove: true,
	}
	for range 2 {
		if err := config.reconcile(context.Background(), server.Client()); err != nil {
			t.Fatal(err)
		}
	}
	if !removed.Load() {
		t.Fatal("the selected mirror was not deleted")
	}
}

func TestNativeRefPreflight(t *testing.T) {
	source := map[string]string{"refs/heads/master": "current", "refs/heads/topic": "new"}
	for _, test := range []struct {
		name string
		dest map[string]string
		want bool
	}{
		{"additive", map[string]string{"refs/heads/master": "current"}, true},
		{"recoverable-development", map[string]string{"refs/heads/topic": "new"}, true},
		{"destination-only", map[string]string{"refs/heads/other": "keep"}, false},
		{"divergent", map[string]string{"refs/heads/topic": "keep"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := verifyRefs(source, test.dest, "master") == nil; got != test.want {
				t.Fatalf("preflight accepted=%t, expected %t", got, test.want)
			}
		})
	}
	if err := verifyRefs(source, nil, "main"); err == nil {
		t.Fatal("preflight accepted a missing trunk")
	}
}
