package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// forgejoPullEvidence identifies an observed PR without copying user-authored text into the report.
type forgejoPullEvidence struct {
	// Number identifies the PR within the selected repository.
	Number int `json:"number"`
	// URL locates the PR on the selected forge.
	URL string `json:"url"`
	// Base identifies the destination branch.
	Base string `json:"base"`
	// HeadOID identifies the PR candidate.
	HeadOID string `json:"head_oid"`
	// State identifies an open or closed PR.
	State string `json:"state"`
}

// forgejoPublication reports a read-only observation of the selected candidate.
type forgejoPublication struct {
	// Repository identifies the selected forge repository.
	Repository remoteRepository `json:"repository"`
	// Branch is the local candidate branch.
	Branch string `json:"branch"`
	// Base is the expected destination branch.
	Base string `json:"base"`
	// BaseOID is the destination branch tip on Forgejo.
	BaseOID string `json:"base_oid"`
	// LocalHeadOID is the candidate commit.
	LocalHeadOID string `json:"local_head_oid"`
	// RemoteHeadOID is the Forgejo branch tip, empty when absent.
	RemoteHeadOID string `json:"remote_head_oid,omitempty"`
	// PullRequests identifies candidate same-repository pulls, including closed history.
	PullRequests []forgejoPullEvidence `json:"pull_requests"`
	// PublicationVerified confirms the open PR refs and projected metadata only.
	PublicationVerified bool `json:"publication_verified"`
	// NextAction distinguishes branch preparation, PR creation and review.
	NextAction string `json:"next_action"`
}

// newInspectPublicationCommand inspects a Forgejo candidate without obtaining a mutation capability.
func newInspectPublicationCommand(
	ctx context.Context,
	config *deliveryConfig,
	getenv func(string) string,
	out io.Writer,
	runner commandRunner,
	transport http.RoundTripper,
) *cobra.Command {
	return &cobra.Command{
		Use:   "inspect-publication",
		Short: "Inspect Forgejo branch and PR publication",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if config.Base == "" {
				return fmt.Errorf("specify the expected pull request base with --base")
			}
			if config.Forge != "" && config.Forge != "auto" && config.Forge != "forgejo" {
				return fmt.Errorf("inspect-publication requires a Forgejo remote")
			}
			selected, err := captureDeliveryRemote(ctx, *config, getenv, runner)
			if err != nil {
				return fmt.Errorf("identify Forgejo remote: %w", err)
			}
			if !selected.identity.supportsForgejoInspection() {
				return fmt.Errorf("repository host %q does not support direct Forgejo API inspection", selected.identity.Host)
			}
			if err := selected.git.checkBranch(ctx, config.Base); err != nil {
				return fmt.Errorf("validate expected base: %w", err)
			}
			host := "https://" + selected.identity.Host
			token := getenv("FORGEJO_API_TOKEN")
			if token != "" && !strings.EqualFold(strings.TrimSuffix(getenv("FORGEJO_HOST"), "/"), host) {
				return fmt.Errorf("FORGEJO_HOST must match the selected HTTPS origin when using FORGEJO_API_TOKEN")
			}
			client := forgejoReader{
				client: &http.Client{
					Transport:     transport,
					Timeout:       15 * time.Second,
					CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
				},
				endpoint: host + "/api/v1/repos/" + url.PathEscape(selected.identity.Owner) + "/" + url.PathEscape(selected.identity.Name),
				token:    token,
			}
			readContext, cancel := context.WithTimeout(ctx, time.Minute)
			defer cancel()
			report, err := client.inspect(readContext, selected, config.Base)
			if err != nil {
				return fmt.Errorf("inspect Forgejo publication: %w", err)
			}
			if err := writeJSON(out, report); err != nil {
				return fmt.Errorf("write publication report: %w", err)
			}
			return nil
		},
	}
}

// forgejoReader performs bounded GET requests against one selected repository.
type forgejoReader struct {
	// client applies the operation timeout and redirect policy.
	client *http.Client
	// endpoint identifies the HTTPS API repository root.
	endpoint string
	// token is optional and scoped to the verified host.
	token string
}

// read decodes one complete JSON response. A missing resource is distinct from a failed read.
func (f forgejoReader) read(ctx context.Context, resource string, output any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint+resource, nil)
	if err != nil {
		return false, fmt.Errorf("construct Forgejo request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if f.token != "" {
		req.Header.Set("Authorization", "token "+f.token)
	}
	res, err := f.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("read Forgejo API: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Forgejo GET returned HTTP %d", res.StatusCode)
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return false, fmt.Errorf("read Forgejo response: %w", err)
	}
	if len(data) > limit {
		return false, fmt.Errorf("Forgejo response exceeds %d bytes", limit)
	}
	if err := json.Unmarshal(data, output); err != nil {
		return false, fmt.Errorf("decode Forgejo response: %w", err)
	}
	return true, nil
}

// branchTip verifies the identity and object ID in a branch response.
func (f forgejoReader) branchTip(ctx context.Context, branch string) (string, error) {
	var response struct {
		Name   string
		Commit struct{ ID string }
	}
	found, err := f.read(ctx, "/branches/"+url.PathEscape(branch), &response)
	if err != nil {
		return "", fmt.Errorf("read branch %q: %w", branch, err)
	}
	if !found {
		return "", nil
	}
	if response.Name != branch || !isObjectID(response.Commit.ID) {
		return "", fmt.Errorf("Forgejo returned incomplete or mismatched branch %q", branch)
	}
	return response.Commit.ID, nil
}

// forgejoRef identifies a PR branch in its originating repository.
type forgejoRef struct {
	// Ref is the short branch name.
	Ref string
	// SHA is the provider-observed commit.
	SHA string
	// Repo identifies the owner and repository.
	Repo struct {
		FullName string `json:"full_name"`
	}
}

// forgejoPull holds the fields required to verify a PR identity and projection.
type forgejoPull struct {
	// Number is the repository-local PR identifier.
	Number int
	// URL identifies the PR on the selected forge.
	URL string `json:"html_url"`
	// State identifies open or closed PRs.
	State string
	// Title is the PR subject.
	Title string
	// Body is the PR description.
	Body string
	// Base is the target repository and ref.
	Base forgejoRef
	// Head is the source repository and ref.
	Head forgejoRef
}

// pullRequests reads all pages, even short pages on instances with lower page-size limits.
func (f forgejoReader) pullRequests(ctx context.Context, repo remoteRepository, branch string) ([]pullRequest, error) {
	result := []pullRequest{}
	metadataBytes := 0
	seen := map[int]bool{}
	target := repo.Owner + "/" + repo.Name
	query := url.Values{"head": {branch}, "state": {"all"}, "sort": {"oldest"}, "limit": {"50"}}
	for page := 1; page <= 100; page++ {
		query.Set("page", strconv.Itoa(page))
		var rows []forgejoPull
		found, err := f.read(ctx, "/pulls?"+query.Encode(), &rows)
		if err != nil {
			return nil, fmt.Errorf("read pull request page %d: %w", page, err)
		}
		if !found || rows == nil {
			return nil, fmt.Errorf("Forgejo did not return a pull request list")
		}
		if len(rows) == 0 {
			return result, nil
		}
		for _, pr := range rows {
			if pr.Number <= 0 || seen[pr.Number] || !strings.EqualFold(pr.Base.Repo.FullName, target) ||
				pr.Head.Ref != branch || pr.Head.Repo.FullName == "" {
				return nil, fmt.Errorf("inconsistent pull request identity on page %d", page)
			}
			seen[pr.Number] = true
			if !strings.EqualFold(pr.Head.Repo.FullName, target) {
				continue
			}
			expectedURL := "https://" + repo.Host + "/" + url.PathEscape(repo.Owner) + "/" + url.PathEscape(repo.Name) + "/pulls/" + strconv.Itoa(pr.Number)
			if pr.URL != expectedURL {
				return nil, fmt.Errorf("pull request %d URL differs from the selected repository", pr.Number)
			}
			metadataBytes += len(pr.Title) + len(pr.Body)
			if metadataBytes > 8<<20 {
				return nil, fmt.Errorf("Forgejo pull request metadata exceeds inspection limit")
			}
			candidate := pullRequest{
				ID: strconv.Itoa(pr.Number), Number: pr.Number, URL: pr.URL,
				State: pr.State, Title: pr.Title, Body: pr.Body,
				BaseRefName: pr.Base.Ref, BaseRefOID: pr.Base.SHA,
				HeadRefName: pr.Head.Ref, HeadRefOID: pr.Head.SHA,
				HeadRepositoryOwner: repo.Owner, HeadRepositoryName: repo.Name,
			}
			if err := validatePullRequest(candidate); err != nil {
				return nil, fmt.Errorf("validate Forgejo pull request %d: %w", pr.Number, err)
			}
			result = append(result, candidate)
		}
	}
	return nil, fmt.Errorf("Forgejo pull request pagination exceeded the inspection limit")
}

// inspect correlates the current local candidate, selected remote branches, and PR metadata.
func (f forgejoReader) inspect(ctx context.Context, remote deliveryRemote, base string) (*forgejoPublication, error) {
	branch, head, err := remote.git.branchHead(ctx)
	if err != nil {
		return nil, fmt.Errorf("read local candidate: %w", err)
	}
	if branch == base {
		return nil, fmt.Errorf("feature and base branch are identical")
	}
	report := &forgejoPublication{
		Repository:   remote.identity,
		Branch:       branch,
		LocalHeadOID: head,
		Base:         base,
		NextAction:   "inspect_branch",
	}
	report.BaseOID, err = f.branchTip(ctx, base)
	if err != nil {
		return nil, fmt.Errorf("inspect base: %w", err)
	}
	if report.BaseOID == "" {
		return nil, fmt.Errorf("expected base branch %q is absent or unreadable", base)
	}
	pulls, err := f.pullRequests(ctx, remote.identity, branch)
	if err != nil {
		return nil, fmt.Errorf("inspect matching pull requests: %w", err)
	}
	report.PullRequests = make([]forgejoPullEvidence, 0, len(pulls))
	for _, pr := range pulls {
		report.PullRequests = append(report.PullRequests, forgejoPullEvidence{
			Number: pr.Number, URL: pr.URL, Base: pr.BaseRefName, HeadOID: pr.HeadRefOID, State: pr.State,
		})
	}
	report.RemoteHeadOID, err = f.branchTip(ctx, branch)
	if err != nil {
		return nil, fmt.Errorf("inspect remote candidate: %w", err)
	}
	if err := remote.git.requireBranchHead(ctx, branch, head); err != nil {
		return nil, fmt.Errorf("recheck local candidate: %w", err)
	}
	if report.RemoteHeadOID != head {
		return report, nil
	}
	// A closed or merged pull request is history for the candidate; only
	// ambiguous open matches require inspection before proceeding.
	selected, refusals := selectOpenPullRequest(pulls)
	if len(refusals) > 0 && countOpenPullRequests(pulls) > 1 {
		report.NextAction = "inspect_pull_request"
		return report, nil
	}
	projection, err := remote.git.projection(ctx, head)
	if err != nil {
		return nil, fmt.Errorf("read candidate PR projection: %w", err)
	}
	if selected == nil {
		rangeParents, err := remote.git.text(ctx, "rev-list", "--parents", "-n", "1", head)
		if err != nil {
			return nil, fmt.Errorf("read candidate parents: %w", err)
		}
		if rangeParents == head+" "+report.BaseOID {
			report.NextAction = "create_pull_request"
		}
		return report, nil
	}
	report.NextAction = "inspect_pull_request"
	if selected.HeadRefOID == head && pullRequestMatchesProjection(*selected, projection, base, branch) {
		report.PublicationVerified = true
		report.NextAction = "inspect_reviews"
	}
	return report, nil
}
