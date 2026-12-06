package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// repository identifies a repository and its pull request list endpoint.
type repository struct {
	// name is the owner and repository name displayed in the report.
	name string
	// web is the repository's browser URL.
	web string
	// api locates the pull request list endpoint.
	api url.URL
	// forge selects the API's pagination parameters.
	forge string
}

// pullRequest is the subset shared by both forge list APIs.
type pullRequest struct {
	// Number identifies a pull request within the repository.
	Number int `json:"number"`
	// State distinguishes open pull requests from unmerged closures.
	State string `json:"state"`
	// CreatedAt records when the pull request was opened.
	CreatedAt time.Time `json:"created_at"`
	// MergedAt is zero for a pull request that was never merged.
	MergedAt time.Time `json:"merged_at"`
	// ClosedAt records the forge's latest closure, if present.
	ClosedAt time.Time `json:"closed_at"`
}

// parseRepository derives the endpoint from a user-facing repository URL.
func parseRepository(forge, rawURL string) (repository, error) {
	if rawURL == "" {
		return repository{}, fmt.Errorf("--repo is required")
	}
	web, err := url.Parse(rawURL)
	if err != nil {
		return repository{}, fmt.Errorf("invalid --repo URL")
	}
	if (web.Scheme != "https" && web.Scheme != "http") || web.Hostname() == "" ||
		web.User != nil || web.RawQuery != "" || web.ForceQuery || web.Fragment != "" {
		return repository{}, fmt.Errorf("--repo must be an HTTP(S) repository URL without credentials, query, or fragment")
	}

	path := strings.Trim(web.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return repository{}, fmt.Errorf("--repo must include an owner and repository name")
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return repository{}, fmt.Errorf("--repo contains an invalid path segment")
		}
	}
	parts[len(parts)-1] = strings.TrimSuffix(parts[len(parts)-1], ".git")
	if parts[len(parts)-1] == "" {
		return repository{}, fmt.Errorf("--repo must include a repository name")
	}
	name := strings.Join(parts[len(parts)-2:], "/")
	api := url.URL{Scheme: web.Scheme, Host: web.Host}
	switch forge {
	case "forgejo":
		prefix := strings.Join(parts[:len(parts)-2], "/")
		api.Path = "/" + strings.TrimPrefix(prefix+"/api/v1/repos/"+name+"/pulls", "/")
	case "github":
		if len(parts) != 2 {
			return repository{}, fmt.Errorf("GitHub repository URLs must have the path /owner/repository")
		}
		api.Path = "/api/v3/repos/" + name + "/pulls"
		if strings.EqualFold(web.Host, "github.com") {
			api.Scheme = "https"
			api.Host = "api.github.com"
			api.Path = "/repos/" + name + "/pulls"
		}
	default:
		return repository{}, fmt.Errorf("--forge must be forgejo or github")
	}
	web.Path = "/" + strings.Join(parts, "/")
	web.RawPath = ""
	return repository{name: name, web: web.String(), api: api, forge: forge}, nil
}

// listPullRequests reads every page so older PRs closed in the window count.
func (repo repository) listPullRequests(ctx context.Context, token string) ([]pullRequest, error) {
	client := &http.Client{
		Timeout: 45 * time.Second,
		// Avoid following a moved endpoint or forwarding credentials.
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	query := url.Values{"state": {"all"}}
	if repo.forge == "forgejo" {
		query.Set("limit", "100")
		query.Set("sort", "oldest")
	} else {
		query.Set("per_page", "100")
		query.Set("sort", "created")
		query.Set("direction", "asc")
	}

	var pulls []pullRequest
	seen := make(map[int]bool)
	for page := 1; ; page++ {
		query.Set("page", strconv.Itoa(page))
		endpoint := repo.api
		endpoint.RawQuery = query.Encode()
		records, err := requestPage(ctx, client, endpoint, token, repo.forge)
		if err != nil {
			return nil, fmt.Errorf("fetch page %d: %w", page, err)
		}
		if len(records) == 0 {
			return pulls, nil
		}
		start := len(pulls)
		for _, record := range records {
			if !seen[record.Number] {
				pulls = append(pulls, record)
				seen[record.Number] = true
			}
		}
		if len(pulls) == start {
			return nil, fmt.Errorf("page %d returned only previously seen pull requests", page)
		}
	}
}

// requestPage retrieves and decodes one page without logging headers or bodies.
func requestPage(ctx context.Context, client *http.Client, endpoint url.URL, token, forge string) ([]pullRequest, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("construct pull request list request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if token != "" {
		scheme := "Bearer"
		if forge == "forgejo" {
			scheme = "token"
		}
		request.Header.Set("Authorization", scheme+" "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request pull request list: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pull request API returned HTTP %d", response.StatusCode)
	}
	var records []pullRequest
	if err := json.NewDecoder(response.Body).Decode(&records); err != nil {
		return nil, fmt.Errorf("decode pull request list: %w", err)
	}
	if records == nil {
		return nil, fmt.Errorf("pull request API returned null instead of a list")
	}
	for _, record := range records {
		if record.Number < 1 || record.CreatedAt.IsZero() {
			return nil, fmt.Errorf("pull request record is missing its number or creation time")
		}
	}
	return records, nil
}
