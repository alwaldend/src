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
	old := runTestGitInput(t, f.work, "Earlier title\n\nEarlier description\n\n"+commitDisclaimer+"\n",
		"commit-tree", head+"^{tree}", "-p", base)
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
		{"absent", "inspect_branch"},
		{"update", "inspect_branch"},
		{"human_edit", "inspect_branch"},
		{"advanced", "inspect_reviews"},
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
					tip := base
					if test.name == "advanced" {
						tip = old
					}
					payload = map[string]any{"name": "master", "commit": map[string]string{"id": tip}}
				case "/api/v1/repos/owner/repo/branches/feature":
					oid := head
					switch test.name {
					case "absent":
						status = http.StatusNotFound
					case "update", "human_edit":
						oid = old
					case "diverged":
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
					body, tip := projection.Body, head
					number := 42
					switch q.Get("page") {
					case "1":
						repo = "fork/repo"
						number = 41
					case "2":
						switch test.name {
						case "pushed", "diverged", "absent":
							payload = []any{}
						case "update", "human_edit":
							tip, title = old, "Earlier title"
							body = "Earlier description\n\n" + pullRequestDisclaimer
							if test.name == "human_edit" {
								body = "Edited by a reviewer"
							}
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
							"title":    title, "body": body,
							"base": apiRef("master", base, target),
							"head": apiRef("feature", tip, repo),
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
			run := func(args ...string) (string, error) {
				t.Helper()
				var output strings.Builder
				cmd := newInspectPublicationCommand(context.Background(), &config, func(string) string { return "" }, &output, &execRunner{}, transport)
				cmd.SilenceUsage, cmd.SilenceErrors = true, true
				cmd.SetArgs(args)
				err := cmd.Execute()
				return output.String(), err
			}
			output, err := run()
			if test.next == "" {
				if err == nil || output != "" {
					t.Fatalf("inconclusive inventory produced %q, err=%v", output, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var result forgejoPublication
			if err := json.Unmarshal([]byte(output), &result); err != nil {
				t.Fatal(err)
			}
			if result.NextAction != test.next || result.LocalHeadOID != head || result.PublicationVerified != (test.next == "inspect_reviews") || requests < 3 {
				t.Fatalf("unexpected result %+v, requests=%d", result, requests)
			}
			check := func(wantOK bool, args ...string) string {
				t.Helper()
				value, checkErr := run(args...)
				if (checkErr == nil) != wantOK || (value != "") != wantOK {
					t.Fatalf("check %v returned %q, err=%v", args, value, checkErr)
				}
				return value
			}
			check(test.name == "published", "--branch", "feature", "--check-published", head, "--pr", "42")
			switch test.name {
			case "absent":
				check(true, "--branch", "feature", "--check-push", head, "--lease", "absent")
				check(false, "--branch", "feature", "--check-push", head, "--lease", old)
				check(false, "--branch", "feature", "--check-push", head)
				check(false, "--branch", "other", "--check-push", head, "--lease", "absent")
				check(false, "--branch", "feature", "--check-push", old, "--lease", "absent")
				check(false, "--branch", "feature", "--check-push", "", "--lease", "absent")
			case "update", "human_edit":
				value := check(test.name == "update", "--branch", "feature", "--check-push", head, "--lease", old, "--pr", "42", "--print-pr-body")
				if test.name == "update" && value != projection.Body {
					t.Fatalf("incorrect PR body %q", value)
				}
				check(false, "--branch", "feature", "--check-push", head, "--lease", old)
			case "published":
				check(false, "--branch", "feature", "--check-published", head, "--pr", "43")
				check(false, "--branch", "feature", "--check-published", head, "--pr", "42", "--lease", old)
				check(false, "--branch", "feature", "--check-push", head, "--lease", "absent")
				writeTestFile(t, filepath.Join(f.work, "feature.txt"), "unreviewed\n")
				check(false, "--branch", "feature", "--check-published", head, "--pr", "42")
				writeTestFile(t, filepath.Join(f.work, "feature.txt"), "feature\n")
			}
		})
	}
}
