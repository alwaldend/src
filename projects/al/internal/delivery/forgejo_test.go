package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

// publicationTransport serves Forgejo API responses without a network dependency.
type publicationTransport func(*http.Request) (*http.Response, error)

// RoundTrip implements the HTTP test transport.
func (f publicationTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// TestForgejoPublicationRecovery checks the CLI result before and after PR creation.
func TestForgejoPublicationRecovery(t *testing.T) {
	f := newIntegrationDeliveryFixture(t)
	prepared := f.prepare(t)
	head := prepared.HeadOID
	base := prepared.Inspection.BaseOID
	// T3 worktrees share the repository branch namespace. Its full listing can
	// exceed the subprocess output budget even though one ref is requested.
	for i := 0; i < 1000; i++ {
		writeTestFile(t, filepath.Join(f.work, ".git", "refs", "heads", fmt.Sprintf("other-task-%04d", i)), head+"\n")
	}

	runTestGit(t, f.work, "remote", "set-url", "origin", "https://codeberg.org/owner/repo.git")
	apiRef := func(branch, oid, repo string) map[string]any {
		return map[string]any{"ref": branch, "sha": oid, "repo": map[string]string{"full_name": repo}}
	}
	projection, err := f.delivery.repository.projection(context.Background(), head)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		// name selects the simulated publication state.
		name string
		// next is the expected next action in a conclusive observation.
		next string
	}{
		{"pushed", "create_pull_request"},
		{"published", "inspect_reviews"},
		{"edited", "inspect_pull_request"},
		{"closed", "create_pull_request"},
		{"ambiguous", "inspect_pull_request"},
		{"diverged", "inspect_branch"},
		{"read_error", ""},
		{"wrong_repo", ""},
		{"malformed", ""},
		{"duplicate", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			requests := 0
			transport := publicationTransport(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.Method != "GET" || req.URL.Host != "codeberg.org" {
					t.Fatalf("unexpected request %s %s", req.Method, req.URL)
				}
				var payload any
				status := 200
				switch req.URL.Path {
				case "/api/v1/repos/owner/repo/branches/master":
					payload = map[string]any{"name": "master", "commit": map[string]string{"id": base}}
				case "/api/v1/repos/owner/repo/branches/feature":
					oid := head
					if test.name == "diverged" {
						oid = base
					}
					payload = map[string]any{"name": "feature", "commit": map[string]string{"id": oid}}
				case "/api/v1/repos/owner/repo/pulls":
					q := req.URL.Query()
					if q.Get("head") != "feature" || q.Get("state") != "all" {
						t.Fatal("missing exact head and history query")
					}
					repo := "owner/repo"
					state := "open"
					title := projection.Title
					number := 42
					switch q.Get("page") {
					case "1":
						repo = "fork/repo"
						number = 41
					case "2":
						switch test.name {
						case "pushed", "diverged":
							payload = []any{}
						case "read_error":
							status = 503
						case "edited":
							title = "Human edit"
						case "closed":
							state = "closed"
						case "ambiguous":
							payload = []any{
								map[string]any{
									"number":   42,
									"state":    "open",
									"html_url": "https://codeberg.org/owner/repo/pulls/42",
									"title":    projection.Title,
									"body":     projection.Body,
									"base":     apiRef("master", base, "owner/repo"),
									"head":     apiRef("feature", head, "owner/repo"),
								},
								map[string]any{
									"number":   43,
									"state":    "open",
									"html_url": "https://codeberg.org/owner/repo/pulls/43",
									"title":    projection.Title,
									"body":     projection.Body,
									"base":     apiRef("master", base, "owner/repo"),
									"head":     apiRef("feature", head, "owner/repo"),
								},
							}
						case "malformed":
							payload = map[string]string{"error": "missing inventory"}
						case "duplicate":
							number = 41
						}
					default:
						payload = []any{}
					}
					if payload == nil {
						target := "owner/repo"
						if test.name == "wrong_repo" {
							target = "other/repo"
						}
						payload = []any{map[string]any{
							"number": number, "state": state,
							"html_url": fmt.Sprintf("https://codeberg.org/owner/repo/pulls/%d", number),
							"title":    title, "body": projection.Body,
							"base": apiRef("master", base, target),
							"head": apiRef("feature", head, repo),
						}}
					}
				default:
					t.Fatalf("unexpected API path %s", req.URL)
				}
				data, err := json.Marshal(payload)
				if err != nil {
					t.Fatal(err)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})
			config := deliveryConfig{Repository: f.work, Remote: "origin", Base: "master", GitCLI: "git", Forge: "auto"}
			var output strings.Builder
			cmd := newInspectPublicationCommand(context.Background(), &config, func(string) string { return "" }, &output, &execRunner{}, transport)
			cmd.SetArgs(nil)
			err := cmd.Execute()
			if test.next == "" {
				if err == nil || output.Len() > 0 {
					t.Fatalf("inconclusive inventory produced %q, err=%v", output.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var result forgejoPublication
			if err := json.Unmarshal([]byte(output.String()), &result); err != nil {
				t.Fatal(err)
			}
			if result.NextAction != test.next || result.LocalHeadOID != head || result.PublicationVerified != (test.name == "published") || requests < 3 {
				t.Fatalf("unexpected result %+v, requests=%d", result, requests)
			}
		})
	}
}
