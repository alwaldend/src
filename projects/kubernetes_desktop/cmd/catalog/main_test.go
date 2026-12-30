package main

import (
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// browser models the PodTemplate returned by the namespaced API.
const browser = `{
  "metadata":{"name":"firefox","annotations":{
    "desktop.alwaldend.com/name":"Firefox",
    "desktop.alwaldend.com/icon":"web-browser"
  }},
  "template":{"spec":{"restartPolicy":"Never","containers":[{"name":"firefox","image":"browser"}]}}
}`

// writeFixture stores a mock API response or projected service account file.
func writeFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// testCluster serves the current catalog fixture over a trusted test connection.
func testCluster(t *testing.T, jobs func(http.ResponseWriter, *http.Request, string)) (cluster, string) {
	t.Helper()
	dir := t.TempDir()
	writeFixture(t, filepath.Join(dir, "token"), "first")
	writeFixture(t, filepath.Join(dir, "namespace"), "session")
	writeFixture(t, filepath.Join(dir, "list"), `{"items":[`+browser+`]}`)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/namespaces/session/podtemplates", func(w http.ResponseWriter, r *http.Request) {
		token, err := os.ReadFile(filepath.Join(dir, "token"))
		if err != nil || r.Header.Get("Authorization") != "Bearer "+string(token) ||
			r.URL.Query().Get("labelSelector") != "desktop.alwaldend.com/application=true" {
			t.Error("catalog query lacks projected credentials or label selector")
		}
		http.ServeFile(w, r, filepath.Join(dir, "list"))
	})
	if jobs != nil {
		handleJob := func(w http.ResponseWriter, r *http.Request) { jobs(w, r, dir) }
		mux.HandleFunc("GET /api/v1/namespaces/session/pods", handleJob)
		mux.HandleFunc("POST /apis/batch/v1/namespaces/session/jobs", handleJob)
		mux.HandleFunc("/apis/batch/v1/namespaces/session/jobs/{name}", handleJob)
	}
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	writeFixture(t, filepath.Join(dir, "ca.crt"), string(ca))
	c, err := connect(server.URL, dir)
	if err != nil {
		t.Fatal(err)
	}
	return c, dir
}

// TestRefresh exercises updates, token rotation, API outages and selective removal.
func TestRefresh(t *testing.T) {
	c, account := testCluster(t, nil)
	dir := t.TempDir()
	path := filepath.Join(dir, "firefox.desktop")
	other := filepath.Join(dir, "editor.desktop")
	writeFixture(t, other, "[Desktop Entry]\nName=Editor\n")
	list := filepath.Join(account, "list")
	for _, title := range []string{"Firefox", "New Browser"} {
		writeFixture(t, list, `{"items":[`+strings.Replace(browser, "Firefox", title, 1)+`]}`)
		if err := c.refresh(t.Context(), dir); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range []string{"Type=Application", "Name=" + title, "Icon=web-browser", "Exec=/usr/local/bin/catalog launch firefox"} {
			if !strings.Contains(string(data), "\n"+line+"\n") {
				t.Errorf("missing desktop entry field %q", line)
			}
		}
		writeFixture(t, filepath.Join(account, "token"), "rotated")
	}
	writeFixture(t, list, `{}`)
	if err := c.refresh(t.Context(), dir); err == nil {
		t.Error("incomplete response accepted")
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("lost last working launcher after failed refresh")
	}
	writeFixture(t, list, `{"items":[]}`)
	if err := c.refresh(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("stale launcher remains")
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != "[Desktop Entry]\nName=Editor\n" {
		t.Error("unmanaged entry changed")
	}
}

// TestUnsafeMetadata rejects injected desktop keys, filenames and command arguments.
func TestUnsafeMetadata(t *testing.T) {
	c, account := testCluster(t, nil)
	dir := t.TempDir()
	items := []string{
		strings.Replace(browser, "firefox", "../outside", 1),
		strings.Replace(browser, "firefox", "foo %u", 1),
		strings.Replace(browser, "Firefox", `Foo\nExec=unexpected`, 1),
		strings.Replace(browser, "web-browser", `bar\nExec=unexpected`, 1),
	}
	writeFixture(t, filepath.Join(account, "list"), `{"items":[`+strings.Join(items, ",")+`]}`)
	if err := c.refresh(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Error("published an unsafe launcher")
	}
}

// TestLaunch models the API server's atomic create and delayed Job status.
func TestLaunch(t *testing.T) {
	var job atomic.Pointer[json.RawMessage]
	var created atomic.Int32
	c, dir := testCluster(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		if r.Method == http.MethodGet && r.PathValue("name") == "firefox" {
			// A just-created Job has no controller status yet.
			current := job.Load()
			if current == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if strings.Contains(string(*current), "uncountedTerminatedPods") {
				job.Store(nil)
			}
			w.Write(*current)
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer first" ||
			r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected launch request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var submitted struct {
			// Metadata identifies the Job requested by the client.
			Metadata struct {
				// Name must be the same across concurrent requests.
				Name string
			}
			// Spec preserves the submitted pod template and Job policies.
			Spec json.RawMessage
		}
		var raw json.RawMessage
		if json.NewDecoder(r.Body).Decode(&raw) != nil || json.Unmarshal(raw, &submitted) != nil {
			t.Error("invalid Job")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var got, want any
		const spec = `{"backoffLimit":0,"ttlSecondsAfterFinished":0,
		    "template":{"spec":{"restartPolicy":"Never","containers":[{"name":"firefox","image":"browser"}]}}}`
		if json.Unmarshal(submitted.Spec, &got) != nil || json.Unmarshal([]byte(spec), &want) != nil || !reflect.DeepEqual(got, want) {
			t.Error("unexpected application Job spec")
		}
		if submitted.Metadata.Name != "firefox" {
			t.Error("missing application Job name")
		}
		if !job.CompareAndSwap(nil, &raw) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		created.Add(1)
		w.WriteHeader(http.StatusCreated)
	})
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- c.launch(t.Context(), "firefox") }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	writeFixture(t, filepath.Join(dir, "list"), `{"items":[`+strings.Replace(browser, "Firefox", "Browser", 1)+`]}`)
	if err := c.launch(t.Context(), "firefox"); err != nil || created.Load() != 1 {
		t.Fatalf("rapid activations created %d Jobs, last error %v", created.Load(), err)
	}
	for i, outcome := range []string{"succeeded", "failed"} {
		old := *job.Load()
		exiting := json.RawMessage(`{"status":{"uncountedTerminatedPods":{"` + outcome + `":["exited"]}},` + string(old[1:]))
		job.Store(&exiting)
		if err := c.launch(t.Context(), "firefox"); err != nil || created.Load() != int32(i+2) {
			t.Fatalf("relaunch during %s accounting lost: %v", outcome, err)
		}
	}
	writeFixture(t, filepath.Join(dir, "list"), `{"items":[]}`)
	if err := c.launch(t.Context(), "firefox"); err == nil || created.Load() != 3 {
		t.Error("stale click submitted a Job")
	}
}

// TestDelayedExit covers a click before the previous Job reports Firefox's exit.
func TestDelayedExit(t *testing.T) {
	var created, reads atomic.Int32
	var previous json.RawMessage
	c, _ := testCluster(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		switch r.Method {
		case http.MethodPost:
			if created.Load() == 0 {
				if err := json.NewDecoder(r.Body).Decode(&previous); err != nil {
					t.Error(err)
				}
			} else if reads.Load() < 4 {
				w.WriteHeader(http.StatusConflict)
				return
			}
			created.Add(1)
			w.WriteHeader(http.StatusCreated)
		case http.MethodGet:
			switch reads.Add(1) {
			case 1, 2:
				w.Write(append([]byte(`{"status":{"active":1,"ready":1},`), previous[1:]...))
			case 3:
				w.Write(append([]byte(`{"status":{"succeeded":1},`), previous[1:]...))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		default:
			t.Error("must not delete a running browser")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	for range 2 {
		if err := c.launch(t.Context(), "firefox"); err != nil {
			t.Fatal(err)
		}
	}
	if created.Load() != 2 {
		t.Fatal("relaunch consumed by stale running Job")
	}
}

// TestStaleReadyJob reproduces a terminated container in a still-Ready Job.
func TestStaleReadyJob(t *testing.T) {
	var exited, launched atomic.Bool
	c, _ := testCluster(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		switch {
		case r.Method == http.MethodPost:
			if !exited.Load() {
				w.WriteHeader(http.StatusConflict)
				return
			}
			launched.Store(true)
			w.WriteHeader(http.StatusCreated)
		case r.URL.Path == "/api/v1/namespaces/session/pods":
			if r.URL.Query().Get("labelSelector") != "batch.kubernetes.io/controller-uid=old-job" {
				t.Error("must check only the observed Job's pods")
			}
			w.Write([]byte(`{"items":[{"status":{"phase":"Running","containerStatuses":[{"state":{"terminated":{"exitCode":143}}}]}}]}`))
			exited.Store(true)
		case r.Method == http.MethodGet:
			w.Write([]byte(`{"metadata":{"uid":"old-job","labels":{"desktop.alwaldend.com/app":"firefox"},
			    "annotations":{"desktop.alwaldend.com/revision":"old"}},"status":{"active":1,"ready":1}}`))
		default:
			t.Error("must let the old Job finish normally")
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	if err := c.launch(t.Context(), "firefox"); err != nil || !launched.Load() {
		t.Fatalf("relaunch lost while the pod reported a terminated container: %v", err)
	}
}

// TestRelaunch verifies cleanup, ownership and replacement of a stalled launch.
func TestRelaunch(t *testing.T) {
	for _, tc := range []struct {
		// name identifies the prior Job state.
		name string
		// status records the Job controller response.
		status string
		// deleting marks a previous instance still terminating.
		deleting bool
		// replace expects a new Job after cleanup.
		replace bool
		// remove expects foreground deletion of an obsolete launch.
		remove bool
		// reject represents a collision with an unrelated Job.
		reject bool
	}{
		{name: "running previous version", status: `"status":{"active":1,"ready":1}`},
		{name: "terminating", status: `"status":{"active":1,"ready":1}`, deleting: true, replace: true},
		{name: "pod terminating", status: `"status":{"terminating":1,"ready":1}`, replace: true},
		{name: "completed", status: `"status":{"succeeded":1}`, replace: true},
		{name: "failed", status: `"status":{"failed":1}`, replace: true},
		{name: "running before Job readiness", status: `"status":{"active":1}`},
		{name: "superseded pending", status: `"status":{"active":1}`, replace: true, remove: true},
		{name: "foreign Job", reject: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gone, removed, replaced atomic.Bool
			c, _ := testCluster(t, func(w http.ResponseWriter, r *http.Request, _ string) {
				switch r.Method {
				case http.MethodPost:
					if !gone.Load() {
						w.WriteHeader(http.StatusConflict)
						return
					}
					replaced.Store(true)
					w.WriteHeader(http.StatusCreated)
				case http.MethodGet:
					if r.URL.Path == "/api/v1/namespaces/session/pods" {
						if tc.remove {
							w.Write([]byte(`{"items":[{"status":{"phase":"Pending","containerStatuses":[{"state":{"waiting":{}}}]}}]}`))
							return
						}
						w.Write([]byte(`{"items":[{"status":{"phase":"Running","containerStatuses":[{"state":{"running":{}}}]}}]}`))
						return
					}
					if tc.reject {
						w.Write([]byte(`{"metadata":{"name":"firefox"}}`))
						return
					}
					if tc.replace && !tc.remove {
						gone.Store(true)
					}
					var deletion string
					if tc.deleting {
						deletion = `"deletionTimestamp":"2026-12-01T10:00:00Z",`
					}
					w.Write([]byte(`{"metadata":{` + deletion + `"uid":"existing","resourceVersion":"72","labels":{"desktop.alwaldend.com/app":"firefox"},
						"annotations":{"desktop.alwaldend.com/revision":"old"}},` + tc.status + `}`))
				case http.MethodDelete:
					var options struct {
						// PropagationPolicy determines whether deletion waits for pods.
						PropagationPolicy string
						// Preconditions protect a Job that has since become ready.
						Preconditions struct {
							// ResourceVersion must match the observed Job.
							ResourceVersion string
						}
					}
					if r.PathValue("name") != "firefox" || json.NewDecoder(r.Body).Decode(&options) != nil ||
						options.PropagationPolicy != "Foreground" || options.Preconditions.ResourceVersion != "72" {
						t.Error("unsafe Job retirement")
					}
					removed.Store(true)
					gone.Store(true)
					w.WriteHeader(http.StatusAccepted)
				}
			})
			err := c.launch(t.Context(), "firefox")
			if (err != nil) != tc.reject || replaced.Load() != tc.replace || removed.Load() != tc.remove {
				t.Fatalf("replacement %t, retirement %t, error %v", replaced.Load(), removed.Load(), err)
			}
		})
	}
}

// TestDeploymentDuringLaunch changes the catalog while a click waits for cleanup.
func TestDeploymentDuringLaunch(t *testing.T) {
	var attempts atomic.Int32
	c, _ := testCluster(t, func(w http.ResponseWriter, r *http.Request, dir string) {
		switch r.Method {
		case http.MethodPost:
			if attempts.Add(1) == 1 {
				w.WriteHeader(http.StatusConflict)
				return
			}
			var submitted json.RawMessage
			if json.NewDecoder(r.Body).Decode(&submitted) != nil || !strings.Contains(string(submitted), `"image":"updated"`) {
				t.Error("relaunch submitted old template after update")
			}
			w.WriteHeader(http.StatusCreated)
		case http.MethodGet:
			if r.URL.Path == "/api/v1/namespaces/session/pods" {
				w.Write([]byte(`{"items":[]}`))
				return
			}
			updated := strings.Replace(browser, `"image":"browser"`, `"image":"updated"`, 1)
			if err := os.WriteFile(filepath.Join(dir, "list"), []byte(`{"items":[`+updated+`]}`), 0o600); err != nil {
				t.Error(err)
			}
			w.Write([]byte(`{"metadata":{"uid":"updated-job","resourceVersion":"72","labels":{"desktop.alwaldend.com/app":"firefox"},
				"annotations":{"desktop.alwaldend.com/revision":"changed"}}}`))
		case http.MethodDelete:
			t.Error("stale activation tried to delete a newer launch")
			w.WriteHeader(http.StatusConflict)
		}
	})
	if err := c.launch(t.Context(), "firefox"); err != nil || attempts.Load() != 2 {
		t.Fatalf("recheck during rollout failed after %d attempts: %v", attempts.Load(), err)
	}
}

// TestDisplay rejects a leftover Wayland socket after its listener exits.
func TestDisplay(t *testing.T) {
	t.Chdir(t.TempDir())
	const path = "wayland-0"
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	listener.SetUnlinkOnClose(false)
	if err := checkDisplay(path); err != nil {
		t.Error(err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("expected a stale socket")
	}
	if err := checkDisplay(path); err == nil {
		t.Error("stale socket reported ready")
	}
}
