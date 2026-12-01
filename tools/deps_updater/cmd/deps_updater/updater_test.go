package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.alwaldend.com/alwaldend/src/tools/rules_binary_toolchain/pkg/config"
	"github.com/bazelbuild/rules_go/go/runfiles"
)

// editorFlag names the offline binary toolchain CLI in Bazel runfiles.
var editorFlag = flag.String("editor", "", "binary toolchain executable runfile")

// ownerPath identifies the registered shfmt lock in the fixture checkout.
const ownerPath = "third_party/com_github_mvdan_sh/binary_toolchain.json"

// fixtureManagers selects both lock families represented in the fixture checkout.
var fixtureManagers = map[string][]string{"binary_toolchain": {"."}, "pnpm": {"."}}

// listingPath is the releases listing whose request count distinguishes planning from replay.
const listingPath = "/repos/mvdan/sh/releases"

// fixtureTime is the initial policy evaluation and cache fetch time.
var fixtureTime = time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)

// githubTransport routes public GitHub URLs exclusively to the fixture server.
type githubTransport struct {
	// server supplies the local HTTP scheme and authority.
	server *url.URL
}

// RoundTrip preserves release and asset request paths across the loopback transport.
func (tr githubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" || (req.URL.Host != "github.com" && req.URL.Host != "api.github.com") {
		return nil, fmt.Errorf("unexpected public URL %s", req.URL)
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = tr.server.Scheme, tr.server.Host
	response, err := http.DefaultTransport.RoundTrip(clone)
	if err != nil {
		return nil, fmt.Errorf("request fixture URL %s: %w", clone.URL, err)
	}
	return response, nil
}

// TestUpdaterProcess runs one CLI invocation in a fresh process with a fixed clock and loopback publisher.
func TestUpdaterProcess(t *testing.T) {
	root := os.Getenv("DEPS_TEST_ROOT")
	if root == "" {
		t.Skip("invoked by the end-to-end fixture")
	}
	instant, err := time.Parse(time.RFC3339Nano, os.Getenv("DEPS_TEST_NOW"))
	if err != nil {
		t.Fatal(err)
	}
	server, err := url.Parse(os.Getenv("DEPS_TEST_ENDPOINT"))
	if err != nil {
		t.Fatal(err)
	}
	var args []string
	if err := json.Unmarshal([]byte(os.Getenv("DEPS_TEST_ARGS")), &args); err != nil {
		t.Fatal(err)
	}
	p := newGitHubPublisher(root)
	p.client = &http.Client{Transport: githubTransport{server}}
	p.now = func() time.Time { return instant }
	app := &updater{root: root, git: os.Getenv("DEPS_TEST_GIT"), editor: binaryEditor(os.Getenv("DEPS_TEST_EDITOR")), publisher: p, now: instant}
	cmd := command(func() (*updater, error) { return app, nil })
	cmd.SetArgs(append([]string{}, args...))
	cmd.SetOut(os.Stdout)
	cmd.SetErr(os.Stderr)
	if err := cmd.ExecuteContext(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// releaseServer provides fully dated metadata, digest-bound assets and per-path request counts.
type releaseServer struct {
	// mu serializes request state across interrupted and restarted processes.
	mu sync.Mutex
	// counts records all requests independently of the updater cache.
	counts map[string]int
	// versions is the current release listing, newest first.
	versions []string
	// failListing simulates a failed refresh after expiration.
	failListing bool
	// damageAsset selects a download to return with an incorrect checksum.
	damageAsset string
	// pauseAfter counts down to one binary request that waits for cancellation.
	pauseAfter int
	// paused signals that the chosen asset request has reached the server.
	paused chan string
}

// fixtureBinary gives each platform distinct bytes and prints the exact pinned version on execution.
func fixtureBinary(version, name string) string {
	return "#!/bin/sh\n# " + name + "\necho v" + version + "\n"
}

// releaseFiles builds both platform payloads and the publisher's matching SHA-256 list.
func releaseFiles(version string) map[string]string {
	files := map[string]string{}
	var checksums strings.Builder
	for _, arch := range []string{"amd64", "arm64"} {
		name := "shfmt_v" + version + "_linux_" + arch
		files[name] = fixtureBinary(version, name)
		fmt.Fprintf(&checksums, "%x  %s\n", sha256.Sum256([]byte(files[name])), name)
	}
	files["sha256sums.txt"] = checksums.String()
	return files
}

// fixtureRelease represents the GitHub wire fields consumed by both tag and list operations.
type fixtureRelease struct {
	// Tag identifies the exact stable version.
	Tag string `json:"tag_name"`
	// Published records release publication, independent of fetch time.
	Published time.Time `json:"published_at,omitzero"`
	// Assets hold publication evidence for every platform and the checksum list.
	Assets []fixtureAsset `json:"assets"`
}

// fixtureAsset binds a named upload to its authoritative timestamp and checksum.
type fixtureAsset struct {
	// Name is the published filename.
	Name string `json:"name"`
	// State identifies a completed upload.
	State string `json:"state"`
	// Created dates the upload.
	Created time.Time `json:"created_at"`
	// Updated dates the latest change to the upload.
	Updated time.Time `json:"updated_at"`
	// Digest authenticates the payload supplied by releaseFiles.
	Digest string `json:"digest"`
}

// secondOwner tests a newly registered project, independent of the shfmt repository.
const secondOwner = "third_party/org_fixture_widget/binary_toolchain.json"

// widgetList is the separate repository's release listing.
const widgetList = "/repos/fixture-tools/widget/releases"

// widgetURL uses an unprefixed tag and a filename shared by every release version.
const widgetURL = "/fixture-tools/widget/releases/download/1.1.0/widget-x86_64.zip"

// widgetPayload returns a reproducible ZIP archive for the download-and-extract fixture.
func widgetPayload() []byte {
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	header := &zip.FileHeader{Name: "widget", Method: zip.Store}
	header.SetMode(0o755)
	file, err := archive.CreateHeader(header)
	if err != nil {
		panic(err)
	}
	if _, err := fmt.Fprint(file, "#!/bin/sh\necho widget 1.1.0\n"); err != nil {
		panic(err)
	}
	if err := archive.Close(); err != nil {
		panic(err)
	}
	return data.Bytes()
}

// widgetMetadata supplies a release from the unrelated archive publisher with a digest-only asset.
func widgetMetadata() fixtureRelease {
	published := fixtureTime.Add(-30 * 24 * time.Hour)
	return fixtureRelease{Tag: "1.1.0", Published: published, Assets: []fixtureAsset{{Name: "widget-x86_64.zip", State: "uploaded", Created: published, Updated: published, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(widgetPayload()))}}}
}

// metadata describes one exact release, including a young release and an undated upload.
func metadata(version string) fixtureRelease {
	published := fixtureTime.Add(-7 * 24 * time.Hour)
	if version == "3.14.0" {
		published = published.Add(time.Nanosecond)
	}
	r := fixtureRelease{Tag: "v" + version, Published: published}
	if version == "3.17.0" {
		r.Published = time.Time{}
	}
	for name, body := range releaseFiles(version) {
		uploaded := published
		if version == "3.15.0" {
			uploaded = time.Time{}
		}
		r.Assets = append(r.Assets, fixtureAsset{Name: name, State: "uploaded", Created: uploaded, Updated: uploaded, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(body)))})
	}
	return r
}

// ServeHTTP serves public fixture data and makes interruption observable after completed downloads.
func (s *releaseServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	s.mu.Lock()
	s.counts[path]++
	versions := slices.Clone(s.versions)
	failListing := s.failListing
	damageAsset := s.damageAsset
	pause := false
	if strings.Contains(path, "/download/") && strings.HasPrefix(filepath.Base(path), "shfmt_") && s.pauseAfter > 0 {
		s.pauseAfter--
		pause = s.pauseAfter == 0
	}
	s.mu.Unlock()
	if pause {
		body := releaseFiles("3.13.0")[filepath.Base(path)]
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		_, _ = fmt.Fprint(w, body[:len(body)/2])
		_ = http.NewResponseController(w).Flush()
		s.paused <- path
		<-r.Context().Done()
		return
	}
	switch {
	case path == widgetList:
		_ = json.NewEncoder(w).Encode([]fixtureRelease{widgetMetadata()})
	case path == widgetList+"/tags/1.1.0":
		_ = json.NewEncoder(w).Encode(widgetMetadata())
	case path == widgetURL:
		body := string(widgetPayload())
		if damageAsset == widgetURL {
			body = "invalid bytes"
		}
		_, _ = fmt.Fprint(w, body)
	case path == listingPath:
		if failListing {
			http.Error(w, "fixture listing unavailable", http.StatusServiceUnavailable)
			return
		}
		releases := []fixtureRelease{}
		for _, ver := range versions {
			releases = append(releases, metadata(ver))
		}
		_ = json.NewEncoder(w).Encode(releases)
	case strings.HasPrefix(path, listingPath+"/tags/v"):
		_ = json.NewEncoder(w).Encode(metadata(strings.TrimPrefix(path, listingPath+"/tags/v")))
	case strings.HasPrefix(path, "/mvdan/sh/releases/download/v"):
		ver, name, found := strings.Cut(strings.TrimPrefix(path, "/mvdan/sh/releases/download/v"), "/")
		body, ok := releaseFiles(ver)[name]
		if !found || !ok {
			http.NotFound(w, r)
			return
		}
		if path == damageAsset {
			body = "corrupt download"
		}
		_, _ = fmt.Fprint(w, body)
	default:
		http.NotFound(w, r)
	}
}

// count returns the number of downloads or lookups for one exact path.
func (s *releaseServer) count(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[path]
}

// updaterFixture owns an isolated tracked checkout and deterministic publisher for all commands.
type updaterFixture struct {
	// root names the caller checkout, separate from updater staging.
	root string
	// git is the Git command available to both the test and updater.
	git string
	// editor is the identical editor executable used for assertions and updates.
	editor string
	// server counts and controls release requests.
	server *releaseServer
	// endpoint routes child HTTP clients to the fixture server.
	endpoint string
	// now controls the timestamp for each newly launched command.
	now time.Time
}

// fixtureWrite creates a fixture input, executable or retained artifact.
func fixtureWrite(t *testing.T, path string, b []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, mode); err != nil {
		t.Fatal(err)
	}
}

// fixtureRead loads original, updated or saved contents for assertions.
func fixtureRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// writeConfig sets the operator-facing configuration in the caller repository.
func (f *updaterFixture) writeConfig(t *testing.T, managers map[string][]string, ageHours int, overrides map[string]int) {
	t.Helper()
	settings := map[string]any{"managers": managers, "minimumReleaseAgeHours": ageHours}
	if overrides != nil {
		settings["workspaceOverrides"] = overrides
	}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	fixtureWrite(t, filepath.Join(f.root, "tools/deps_updater/config.json"), data, 0o644)
}

// gitCommand operates only on the fixture repository, sharing no developer Git configuration.
func (f *updaterFixture) gitCommand(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), f.git, args...)
	cmd.Dir = f.root
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, b)
	}
	return b
}

// fixtureLock constructs a realistic two-platform binary or single archive configuration.
func fixtureLock(t *testing.T, name string) []byte {
	t.Helper()
	const integrity = "sha256-2fuyqcM9E/R+dhjPNiqRTQKdAqbfEkBk//BP1oinReo="
	version := "3.12.0"
	platforms := []string{"x86_64", "aarch64"}
	if name == "widget" {
		version = "1.0.0"
		platforms = platforms[:1]
	}
	doc := config.Document{Toolchains: []config.Toolchain{{Name: name, Version: version}}}
	for i, cpu := range platforms {
		var action config.Action
		if name == "widget" {
			action.DownloadAndExtract = map[string]any{"url": "https://github.com/fixture-tools/widget/releases/download/1.0.0/widget-x86_64.zip", "output": "out", "sha256": strings.Repeat("a", 64)}
		} else {
			arch := []string{"amd64", "arm64"}[i]
			action.Download = map[string]any{"url": "https://github.com/mvdan/sh/releases/download/v3.12.0/shfmt_v3.12.0_linux_" + arch, "output": "out/shfmt", "executable": true, "integrity": integrity}
		}
		doc.Archives = append(doc.Archives, config.Archive{
			ToolchainName: name, ToolchainVersion: version, ArchiveName: "linux_" + cpu, Binaries: []config.Binary{{Name: name, Path: "out/" + name}},
			Actions: []config.Action{action}, Toolchain: &config.Constraints{ExecCompatibleWith: []string{"@platforms//os:linux", "@platforms//cpu:" + cpu}},
		})
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// fixtureModule registers shfmt through a renaming tag in an included module file.
const fixtureModule = `binaries = use_extension("//tools/rules_binary_toolchain/rules:binary_toolchain_extension.bzl", "binary_toolchain_extension")
binaries.toolchains(lock = "//third_party/com_github_mvdan_sh:binary_toolchain.json", toolchains_map = {"shfmt": "com_github_mvdan_sh"})
use_repo(binaries, "com_github_mvdan_sh")
register_toolchains("@com_github_mvdan_sh//:all")
`

// fixtureBazel exercises the staged consumer command against the verified distdir download.
const fixtureBazel = `#!/bin/sh
set -eu
[ "$PWD" != "$DEPS_TEST_ROOT" ]
[ -f "$PWD/third_party/com_github_mvdan_sh/binary_toolchain.json" ]
for arg do
 case "$arg" in --distdir=*) dir=${arg#--distdir=};; *) continue;; esac
 case " $* " in
  *" @com_github_mvdan_sh//:shfmt_binary -- --version "*)
   for binary in "$dir"/shfmt_v*_linux_amd64; do
     if [ -f "$binary" ]; then exec /bin/sh "$binary" --version; fi
   done;;
  *" build "*" @org_fixture_widget//:widget_binary "*)
   if [ -s "$dir/widget-x86_64.zip" ]; then exit 0; fi;;
 esac
done
exit 62
`

// newUpdaterFixture creates the caller repository, verified tools and controlled publisher.
func newUpdaterFixture(t *testing.T) *updaterFixture {
	t.Helper()
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_AUTHOR_NAME", "Updater Fixture")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.invalid")
	t.Setenv("GIT_COMMITTER_NAME", "Updater Fixture")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.invalid")
	locate := func(key string) string {
		p, err := runfiles.Rlocation(key)
		if err != nil {
			t.Fatal(err)
		}
		p, err = filepath.Abs(p)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	f := &updaterFixture{root: t.TempDir(), git: "git", editor: locate(*editorFlag), now: fixtureTime, server: &releaseServer{counts: map[string]int{}, versions: []string{"3.17.0", "3.15.0", "3.14.0", "3.13.0"}, paused: make(chan string, 1)}}
	for path, data := range map[string]string{
		ownerPath:      string(fixtureLock(t, "shfmt")),
		".gitignore":   "out/\n",
		"MODULE.bazel": "include(\"//third_party/com_github_mvdan_sh:include.MODULE.bazel\")\n",
		"third_party/com_github_mvdan_sh/include.MODULE.bazel": fixtureModule,
		"tools/js/pnpm-lock.yaml":                              "lockfileVersion: '9.0'\n",
		"unrelated.txt":                                        "tracked\n",
	} {
		fixtureWrite(t, filepath.Join(f.root, path), []byte(data), 0o644)
	}
	f.writeConfig(t, fixtureManagers, 168, nil)
	f.gitCommand(t, "init", "-q")
	f.gitCommand(t, "add", ".")
	f.gitCommand(t, "commit", "-qm", "Initial fixture")
	bin := t.TempDir()
	fixtureWrite(t, filepath.Join(bin, "bazel"), []byte(fixtureBazel), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := os.MkdirAll(filepath.Join(f.root, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(f.server)
	t.Cleanup(srv.Close)
	f.endpoint = srv.URL
	return f
}

// process starts a separate updater command with no inherited in-memory metadata or downloads.
func (f *updaterFixture) process(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), path, "-test.run=^TestUpdaterProcess$")
	cmd.Env = append(os.Environ(), "DEPS_TEST_ROOT="+f.root, "DEPS_TEST_EDITOR="+f.editor, "DEPS_TEST_GIT="+f.git, "DEPS_TEST_ENDPOINT="+f.endpoint, "DEPS_TEST_NOW="+f.now.Format(time.RFC3339Nano), "DEPS_TEST_ARGS="+string(data))
	return cmd
}

// run checks success or failure at the public command boundary and returns the report or diagnostic.
func (f *updaterFixture) run(t *testing.T, success bool, args ...string) []byte {
	t.Helper()
	result, err := f.process(t, args...).CombinedOutput()
	if (err == nil) != success {
		t.Fatalf("deps_updater %v, error %v, output:\n%s", args, err, result)
	}
	return result
}

// checkOfflineReplay exports the installed group and repeats the edit on the original lock with the standalone editor.
func (f *updaterFixture) checkOfflineReplay(t *testing.T, before, after []byte) {
	t.Helper()
	work := t.TempDir()
	fixtureWrite(t, filepath.Join(work, "published.json"), after, 0o644)
	fixtureWrite(t, filepath.Join(work, "original.json"), before, 0o644)
	get := []string{"get", "--lock", "published.json", "--toolchain", "shfmt"}
	put := []string{"put", "--lock", "original.json", "--toolchain", "shfmt", "--input", "group.json", "--expect-sha256", fmt.Sprintf("%x", sha256.Sum256(before))}
	run := func(args []string) []byte {
		cmd := exec.CommandContext(t.Context(), f.editor, args...)
		cmd.Dir = work
		cmd.Env = append(cmd.Environ(), "BUILD_WORKSPACE_DIRECTORY="+work, "HTTPS_PROXY=http://127.0.0.1:1", "HTTP_PROXY=http://127.0.0.1:1", "NO_PROXY=")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("offline binary_toolchain %v: %v: %s", args, err, out)
		}
		return out
	}
	group := run(get)
	fixtureWrite(t, filepath.Join(work, "group.json"), group, 0o644)
	run(put)
	if !bytes.Equal(fixtureRead(t, filepath.Join(work, "original.json")), after) {
		t.Fatal("standalone binary_toolchain put did not reproduce the updater's published lock")
	}
	if dir := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); dir != "" {
		args, err := json.MarshalIndent([][]string{get, put}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string][]byte{"original.json": before, "published.json": after, "group.json": group, "commands.json": args} {
			fixtureWrite(t, filepath.Join(dir, "offline", name), data, 0o644)
		}
	}
}

// TestBinaryUpdateReplay checks the normal CLI lifecycle across independent processes.
// A moving latest release, stale preimage, failed refresh, stricter policy, interrupted
// download, or incorrect binary must never replace a caller file with unverified bytes.
func TestBinaryUpdateReplay(t *testing.T) {
	f := newUpdaterFixture(t)
	owner := filepath.Join(f.root, ownerPath)
	saved := filepath.Join(f.root, "out", "plan.json")
	original := fixtureRead(t, owner)
	f.run(t, true)
	if f.server.count(listingPath) != 0 {
		t.Fatal("root invocation queried the publisher")
	}
	report := f.run(t, true, "report", "--plan", saved)
	planBytes := fixtureRead(t, saved)
	var plan updatePlan
	if err := json.Unmarshal(planBytes, &plan); err != nil {
		t.Fatal(err)
	}
	if plan.SchemaVersion != 1 || len(plan.Owners) != 1 {
		t.Fatalf("unexpected plan: %s", planBytes)
	}
	entry := plan.Owners[0]
	if entry.File != ownerPath || entry.Tool != "binary_toolchain" || entry.InputSHA256 != fmt.Sprintf("%x", sha256.Sum256(original)) || !slices.Equal(entry.Updates, []planUpdate{{ID: "shfmt", From: "3.12.0", To: "3.13.0"}}) {
		t.Fatalf("plan selected incorrect owner or target: %s", planBytes)
	}
	if !bytes.Contains(report, []byte("tools/js/pnpm-lock.yaml")) || !bytes.Equal(original, fixtureRead(t, owner)) {
		t.Fatalf("unexpected inventory or checkout after report:\n%s", report)
	}
	listing := f.server.count(listingPath)
	if listing != 1 {
		t.Fatalf("initial report made %d list requests", listing)
	}
	f.server.mu.Lock()
	initialRequests := len(f.server.counts)
	f.server.mu.Unlock()
	if initialRequests != 1 {
		t.Fatalf("report requested %d distinct publisher resources", initialRequests)
	}
	// The caller can exclude the only owner and recover an empty diff without any new lookups.
	empty := filepath.Join(f.root, "out", "empty.json")
	fixtureWrite(t, empty, []byte(`{"schemaVersion":1,"owners":[]}`), 0o644)
	f.run(t, true, "update", "--plan", empty)
	f.run(t, false, "update", "--plan", filepath.Join(f.root, "missing.json"))
	if !bytes.Equal(original, fixtureRead(t, owner)) {
		t.Fatal("empty or missing plan modified lock")
	}
	// Read one second before expiry, then demand a new listing exactly at 24 hours.
	f.now = fixtureTime.Add(24*time.Hour - time.Second)
	freshReport := f.run(t, true, "report")
	if !bytes.Contains(freshReport, []byte("3.14.0")) {
		t.Fatalf("cached metadata was not reconsidered when the release matured: %s", freshReport)
	}
	if f.server.count(listingPath) != listing {
		t.Fatal("cache entry expired before 24 hours")
	}
	f.now = fixtureTime.Add(24 * time.Hour)
	f.server.mu.Lock()
	f.server.failListing = true
	f.server.versions = []string{"3.16.0"}
	f.server.mu.Unlock()
	f.run(t, false, "report", "--plan", saved)
	listing++
	if f.server.count(listingPath) != listing || !bytes.Equal(planBytes, fixtureRead(t, saved)) {
		t.Fatal("a read extended cache expiry or failed refresh replaced saved plan")
	}
	// A policy change after reporting must be respected before any destination edit.
	for _, rule := range []struct {
		// ageHours is the default minimum release age in hours.
		ageHours int
		// overrides applies per-workspace age requirements.
		overrides map[string]int
	}{
		{720, nil},
		{168, map[string]int{"third_party/com_github_mvdan_sh": 720}},
	} {
		f.writeConfig(t, fixtureManagers, rule.ageHours, rule.overrides)
		f.gitCommand(t, "commit", "-qam", "Require thirty-day-old releases for shfmt")
		diagnostic := f.run(t, false, "update", "--plan", saved)
		if !bytes.Contains(diagnostic, []byte("cutoff")) || !bytes.Equal(original, fixtureRead(t, owner)) {
			t.Fatalf("stricter policy did not reject the saved target for age: %s", diagnostic)
		}
	}
	f.writeConfig(t, fixtureManagers, 168, nil)
	f.gitCommand(t, "commit", "-qam", "Restore seven-day policy")
	// A maintainer-edited plan cannot select a release whose assets are dated but whose publication time is absent.
	plan.Owners[0].Updates[0].To = "3.17.0"
	undated, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	undatedFile := filepath.Join(f.root, "out", "undated.json")
	fixtureWrite(t, undatedFile, undated, 0o644)
	if diagnostic := f.run(t, false, "update", "--plan", undatedFile); !bytes.Contains(diagnostic, []byte("no publication time")) || !bytes.Equal(original, fixtureRead(t, owner)) {
		t.Fatalf("replay accepted missing release publication evidence: %s", diagnostic)
	}
	// Interrupt the second platform request after the first was fetched and persisted.
	f.server.mu.Lock()
	f.server.pauseAfter = 2
	f.server.mu.Unlock()
	cmd := f.process(t, "update", "--plan", saved)
	var interrupted bytes.Buffer
	cmd.Stdout = &interrupted
	cmd.Stderr = &interrupted
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var held string
	select {
	case held = <-f.server.paused:
	case err := <-done:
		t.Fatalf("update exited before interruption: %v: %s", err, interrupted.Bytes())
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("second platform request was never issued: %s", interrupted.Bytes())
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("interrupted subprocess exited successfully")
	}
	if !bytes.Equal(original, fixtureRead(t, owner)) {
		t.Fatal("interrupted update published its staged lock")
	}
	// Serve damaged bytes for the missing asset once. The next invocation must retry only it.
	f.server.mu.Lock()
	f.server.damageAsset = held
	f.server.mu.Unlock()
	f.run(t, false, "update", "--plan", saved)
	if !bytes.Equal(original, fixtureRead(t, owner)) {
		t.Fatal("incorrect checksum changed lock")
	}
	f.server.mu.Lock()
	f.server.damageAsset = ""
	f.server.mu.Unlock()
	f.run(t, true, "update", "--plan", saved)
	for name := range releaseFiles("3.13.0") {
		path := "/mvdan/sh/releases/download/v3.13.0/" + name
		want := 1
		if path == held {
			want = 3
		}
		if got := f.server.count(path); got != want {
			t.Errorf("requests for %s = %d, want %d", path, got, want)
		}
	}
	if f.server.count(listingPath) != listing || f.server.count(listingPath+"/tags/v3.13.0") != 1 {
		t.Fatal("replay fetched a listing or repeated cached tag metadata")
	}
	updated := fixtureRead(t, owner)
	f.checkOfflineReplay(t, original, updated)
	var result config.Document
	if err := json.Unmarshal(updated, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Toolchains, []config.Toolchain{{Name: "shfmt", Version: "3.13.0"}}) || !bytes.Contains(updated, []byte("shfmt_v3.12.0_linux_arm64")) {
		t.Fatalf("wrong active version or missing archive history: %s", updated)
	}
	for name, body := range releaseFiles("3.13.0") {
		if !strings.HasPrefix(name, "shfmt_") {
			continue
		}
		sum := sha256.Sum256([]byte(body))
		if !bytes.Contains(updated, []byte("sha256-"+base64.StdEncoding.EncodeToString(sum[:]))) || !bytes.Contains(updated, []byte(name)) {
			t.Fatalf("missing selected asset %q or its independently calculated integrity", name)
		}
	}
	f.run(t, false, "update", "--plan", saved)
	if !bytes.Equal(updated, fixtureRead(t, owner)) {
		t.Fatal("stale plan altered the installed lock")
	}
	if dir := os.Getenv("TEST_UNDECLARED_OUTPUTS_DIR"); dir != "" {
		fixtureWrite(t, filepath.Join(dir, "report.txt"), report, 0o644)
		fixtureWrite(t, filepath.Join(dir, "plan.json"), planBytes, 0o644)
		fixtureWrite(t, filepath.Join(dir, "update.diff"), f.gitCommand(t, "diff", "--", ownerPath), 0o644)
		f.server.mu.Lock()
		counts, err := json.MarshalIndent(f.server.counts, "", "  ")
		f.server.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		fixtureWrite(t, filepath.Join(dir, "requests.json"), counts, 0o644)
	}
	// Damage a fresh cached binary without aging it out. Bare update must redownload it
	// and reproduce the same verified file from the original checkout.
	name := filepath.Base(held)
	hash := sha256.Sum256([]byte(releaseFiles("3.13.0")[name]))
	cached, err := filepath.Glob(filepath.Join(f.root, "out", "deps_updater", "cache", "v1", "*", fmt.Sprintf("%x.asset", hash)))
	if err != nil || len(cached) != 1 {
		t.Fatalf("locate verified download %s: %v, %v", name, cached, err)
	}
	fixtureWrite(t, cached[0], []byte("damaged after a successful download"), 0o600)
	if err := os.Chtimes(cached[0], f.now, f.now); err != nil {
		t.Fatal(err)
	}
	beforeRepair := f.server.count(held)
	f.gitCommand(t, "restore", "--", ownerPath)
	fixtureWrite(t, filepath.Join(f.root, "unrelated.txt"), []byte("user edit\n"), 0o644)
	f.server.mu.Lock()
	f.server.failListing = false
	f.server.versions = []string{"3.13.0"}
	f.server.mu.Unlock()
	f.run(t, true, "update")
	if got := f.server.count(held); got != beforeRepair+1 {
		t.Fatalf("fresh corrupt asset was not repaired, request count %d (was %d)", got, beforeRepair)
	}
	if !bytes.Equal(updated, fixtureRead(t, owner)) || string(fixtureRead(t, filepath.Join(f.root, "unrelated.txt"))) != "user edit\n" {
		t.Fatal("bare update diverged from exact replay or touched an unrelated edit")
	}
	f.run(t, true, "update")
	if !bytes.Equal(updated, fixtureRead(t, owner)) {
		t.Fatal("second bare update changed installed target")
	}
}

// registerWidget adds an archive publisher under a separate toolchain registration.
func (f *updaterFixture) registerWidget(t *testing.T) {
	t.Helper()
	module := strings.NewReplacer(
		`{"shfmt": "com_github_mvdan_sh"}`, `{"widget": "generated_widget"}`,
		`use_repo(binaries, "com_github_mvdan_sh")`, `use_repo(binaries, org_fixture_widget = "generated_widget")`,
		"com_github_mvdan_sh", "org_fixture_widget",
	).Replace(fixtureModule)
	fixtureWrite(t, filepath.Join(f.root, "third_party/org_fixture_widget/include.MODULE.bazel"), []byte(module), 0o644)
	fixtureWrite(t, filepath.Join(f.root, "MODULE.bazel"), []byte("include(\"//third_party/com_github_mvdan_sh:include.MODULE.bazel\")\ninclude(\"//third_party/org_fixture_widget:include.MODULE.bazel\")\n"), 0o644)
	fixtureWrite(t, filepath.Join(f.root, secondOwner), fixtureLock(t, "widget"), 0o644)
	f.gitCommand(t, "add", ".")
	f.gitCommand(t, "commit", "-qm", "Register second toolchain")
}

// TestManagerSelection covers scoped discovery, automatic updates, and exact replay after scope changes.
func TestManagerSelection(t *testing.T) {
	f := newUpdaterFixture(t)
	f.registerWidget(t)
	const pnpmRoot = "tools/examples/v1"
	const nested = pnpmRoot + "/app/pnpm-lock.yaml"
	const sibling = "tools/examples/v10/pnpm-lock.yaml"
	for _, file := range []string{nested, sibling} {
		fixtureWrite(t, filepath.Join(f.root, file), []byte("lockfileVersion: '9.0'\n"), 0o644)
	}
	f.gitCommand(t, "add", "tools")
	f.gitCommand(t, "commit", "-qm", "Add nested and sibling pnpm workspaces")
	saved := filepath.Join(f.root, "out", "selected.json")
	f.writeConfig(t, map[string][]string{"binary_toolchain": {"third_party/com_github_mvdan_sh"}, "pnpm": {pnpmRoot}}, 168, nil)
	f.gitCommand(t, "commit", "-qam", "Limit discovery to two directories")
	report := f.run(t, true, "report", "--plan", saved)
	if !bytes.Contains(report, []byte(nested)) || !bytes.Contains(report, []byte(ownerPath)) ||
		bytes.Contains(report, []byte(sibling)) || bytes.Contains(report, []byte(secondOwner)) || f.server.count(widgetList) != 0 {
		t.Fatalf("unexpected scoped inventory or request for excluded publisher:\n%s", report)
	}
	plan := fixtureRead(t, saved)
	if !bytes.Contains(plan, []byte(ownerPath)) || bytes.Contains(plan, []byte(secondOwner)) {
		t.Fatalf("unexpected scoped plan: %s", plan)
	}
	f.run(t, true, "update")
	if !bytes.Contains(fixtureRead(t, filepath.Join(f.root, ownerPath)), []byte("shfmt_v3.13.0_linux_amd64")) ||
		!bytes.Equal(fixtureRead(t, filepath.Join(f.root, secondOwner)), fixtureLock(t, "widget")) || f.server.count(widgetList) != 0 {
		t.Fatal("automatic update did not respect configured discovery roots")
	}
	f.gitCommand(t, "restore", "--", ownerPath)
	f.writeConfig(t, fixtureManagers, 168, nil)
	f.gitCommand(t, "commit", "-qam", "Enable both toolchains")
	f.run(t, true, "report", "--plan", saved)
	f.writeConfig(t, map[string][]string{"binary_toolchain": {"third_party/com_github_mvdan_sh"}}, 168, nil)
	f.gitCommand(t, "commit", "-qam", "Exclude second toolchain")
	if msg := f.run(t, false, "update", "--plan", saved); !bytes.Contains(msg, []byte(secondOwner)) {
		t.Fatalf("replay did not identify the excluded owner: %s", msg)
	}
	if diff := f.gitCommand(t, "diff", "--", ownerPath, secondOwner); len(diff) != 0 {
		t.Fatalf("replayed part of a plan containing an excluded lock:\n%s", diff)
	}

	f.gitCommand(t, "rm", "MODULE.bazel")
	for _, managers := range []map[string][]string{
		{"pnpm": {pnpmRoot}, "binary_toolchain": {}},
		{},
	} {
		f.writeConfig(t, managers, 168, nil)
		f.gitCommand(t, "commit", "-qam", "Disable binary discovery")
		report := f.run(t, true, "report")
		if bytes.Contains(report, []byte(ownerPath)) || bytes.Contains(report, []byte(nested)) != (len(managers["pnpm"]) > 0) {
			t.Fatalf("unexpected inventory for disabled managers: %s", report)
		}
		f.run(t, true, "update")
		f.run(t, false, "update", "--plan", saved)
		if diff := f.gitCommand(t, "diff", "--", ownerPath, secondOwner); len(diff) != 0 {
			t.Fatalf("updated a disabled manager's lock:\n%s", diff)
		}
	}
}

// TestGitHubToolchainBatch adds a previously unknown archive publisher with a renamed registration.
// A second-owner failure must preserve both locks; a saved subset must skip unselected publishers.
func TestGitHubToolchainBatch(t *testing.T) {
	f := newUpdaterFixture(t)
	f.registerWidget(t)
	saved := filepath.Join(f.root, "out", "batch.json")
	f.run(t, true, "report", "--plan", saved)
	var plan updatePlan
	if err := json.Unmarshal(fixtureRead(t, saved), &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Owners) != 2 {
		t.Fatalf("expected both GitHub projects, got %+v", plan)
	}
	var selected []planOwner
	for _, entry := range plan.Owners {
		if entry.File == secondOwner {
			selected = append(selected, entry)
		}
	}
	if len(selected) != 1 || !slices.Equal(selected[0].Updates, []planUpdate{{ID: "widget", From: "1.0.0", To: "1.1.0"}}) {
		t.Fatalf("unhandled archive publisher %v", plan)
	}
	plan.Owners = selected
	subset, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	subsetPath := filepath.Join(f.root, "out", "widget.json")
	fixtureWrite(t, subsetPath, subset, 0o644)
	rc := filepath.Join(f.root, "tools/bazelrc/project.bazelrc")
	fixtureWrite(t, rc, []byte("# committed project configuration\n"), 0o644)
	fixtureWrite(t, filepath.Join(f.root, ".bazelrc"), []byte("import %workspace%/tools/bazelrc/project.bazelrc\n"), 0o644)
	f.gitCommand(t, "add", ".bazelrc", "tools/bazelrc/project.bazelrc")
	f.gitCommand(t, "commit", "-qm", "Track project Bazel configuration")
	fixtureWrite(t, rc, []byte("build --platforms=//:local_platform\n"), 0o644)
	f.run(t, false, "update", "--plan", subsetPath)
	if !bytes.Equal(fixtureRead(t, filepath.Join(f.root, secondOwner)), fixtureLock(t, "widget")) {
		t.Fatal("changed resolver configuration allowed a lock edit")
	}
	f.gitCommand(t, "restore", "--", "tools/bazelrc/project.bazelrc")
	f.run(t, true, "update", "--plan", subsetPath)
	widget := fixtureRead(t, filepath.Join(f.root, secondOwner))
	var widgetDoc config.Document
	if err := json.Unmarshal(widget, &widgetDoc); err != nil {
		t.Fatal(err)
	}
	for _, archive := range widgetDoc.Archives {
		if archive.ToolchainVersion == "1.1.0" {
			action := archive.Actions[0].DownloadAndExtract
			if action["integrity"] == nil || action["sha256"] != nil {
				t.Fatalf("new archive needs the native rule's SRI integrity field: %+v", action)
			}
		}
	}
	if !bytes.Contains(widget, []byte(widgetURL)) || !bytes.Contains(widget, []byte("/1.0.0/widget-x86_64.zip")) || !bytes.Contains(widget, []byte("download_and_extract")) {
		t.Fatalf("wrong archive selection or missing history: %s", widget)
	}
	if !bytes.Equal(fixtureRead(t, filepath.Join(f.root, ownerPath)), fixtureLock(t, "shfmt")) || f.server.count(listingPath+"/tags/v3.13.0") != 0 {
		t.Fatal("subset touched an unrequested GitHub owner")
	}
	if f.server.count(widgetList) != 1 || f.server.count(widgetList+"/tags/1.1.0") != 0 {
		t.Fatal("exact archive replay refetched metadata from the report")
	}
	// With expired cache entries, inject a bad second archive after shfmt verification.
	f.gitCommand(t, "restore", "--", secondOwner)
	f.now = f.now.Add(24 * time.Hour)
	f.server.mu.Lock()
	f.server.versions = []string{"3.13.0"}
	f.server.damageAsset = widgetURL
	f.server.mu.Unlock()
	f.run(t, false, "update")
	if diff := f.gitCommand(t, "diff", "--", ownerPath, secondOwner); len(diff) != 0 {
		t.Fatalf("failed batch published a partial result:\n%s", diff)
	}
	f.server.mu.Lock()
	f.server.damageAsset = ""
	f.server.mu.Unlock()
	f.run(t, true, "update")
	if !bytes.Equal(widget, fixtureRead(t, filepath.Join(f.root, secondOwner))) || !bytes.Contains(fixtureRead(t, filepath.Join(f.root, ownerPath)), []byte("shfmt_v3.13.0_linux_amd64")) {
		t.Fatal("default update failed to publish both selected versions")
	}
	// A later action that references a versioned path needs a manual mapping.
	var ordered config.Document
	if err := json.Unmarshal(fixtureLock(t, "shfmt"), &ordered); err != nil {
		t.Fatal(err)
	}
	archive := &ordered.Archives[0]
	archive.Actions[0].Download["output"] = "sdk-3.12.0.tar"
	archive.Actions = append(archive.Actions, config.Action{Extract: map[string]any{"archive": "sdk-3.12.0.tar"}})
	orderedData, err := json.Marshal(ordered)
	if err != nil {
		t.Fatal(err)
	}
	fixtureWrite(t, filepath.Join(f.root, ownerPath), orderedData, 0o644)
	report := f.run(t, true, "report", "--plan", saved)
	if !bytes.Contains(report, []byte("versioned action")) || bytes.Contains(fixtureRead(t, saved), []byte(ownerPath)) {
		t.Fatalf("planned an update with an unresolved action reference: %s", report)
	}
}
