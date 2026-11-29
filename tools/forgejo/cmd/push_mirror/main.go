package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	vault "github.com/hashicorp/vault/api"
)

type mirrorConfig struct {
	host, repository, target, forge, username, vaultPath, apiToken string
	// branchFilter holds the exact trunk name and a release namespace wildcard.
	branchFilter string
	// remove selects deletion of the matching mirror.
	remove bool
}

var repositoryPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// remoteNamePattern matches Forgejo's URL-safe base64 mirror names.
var remoteNamePattern = regexp.MustCompile(`^remote_mirror_[A-Za-z0-9_-]+$`)

// objectIDPattern restricts ref tips used in a Forgejo comparison.
var objectIDPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func validRepository(repository string) bool {
	owner, name, found := strings.Cut(repository, "/")
	return found && repositoryPattern.MatchString(repository) && owner != "." && owner != ".." && name != "." && name != ".."
}

type pushMirror struct {
	Name     string `json:"remote_name"`
	Address  string `json:"remote_address"`
	Key      string `json:"public_key"`
	Interval string `json:"interval"`
	Sync     bool   `json:"sync_on_commit"`
	Filter   string `json:"branch_filter"`
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "ensure" && os.Args[1] != "remove") {
		fmt.Fprintln(os.Stderr, "usage: push_mirror ensure|remove")
		os.Exit(2)
	}
	config := mirrorConfig{
		host:         strings.TrimSuffix(os.Getenv("FORGEJO_HOST"), "/"),
		repository:   os.Getenv("FORGEJO_MIRROR_REPOSITORY"),
		target:       os.Getenv("FORGEJO_MIRROR_TARGET"),
		forge:        os.Getenv("FORGEJO_MIRROR_DESTINATION"),
		username:     os.Getenv("FORGEJO_MIRROR_USERNAME"),
		vaultPath:    os.Getenv("FORGEJO_MIRROR_VAULT_PATH"),
		apiToken:     os.Getenv("FORGEJO_API_TOKEN"),
		branchFilter: os.Getenv("FORGEJO_MIRROR_BRANCH_FILTER"),
		remove:       os.Args[1] == "remove",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: rejectRedirect}
	if err := config.reconcile(ctx, client); err != nil {
		fmt.Fprintln(os.Stderr, "push mirror:", err)
		os.Exit(1)
	}
}

func rejectRedirect(_ *http.Request, _ []*http.Request) error {
	return errors.New("unexpected redirect")
}

// reconcile manages the exact mirror described by the source and destination.
func (c mirrorConfig) reconcile(ctx context.Context, client *http.Client) error {
	host, err := url.Parse(c.host)
	if err != nil || host.Scheme != "https" || host.Host == "" || host.User != nil ||
		host.Path != "" || host.RawQuery != "" || host.Fragment != "" || !validRepository(c.repository) || c.apiToken == "" {
		return errors.New("invalid Forgejo mirror configuration")
	}
	external := c.forge == "" && c.target == ""
	destination := "https://" + c.forge + ".com/" + c.target + ".git"
	var token string
	if external {
		record, err := readMirrorRecord(ctx, c.vaultPath, !c.remove)
		if err != nil {
			return fmt.Errorf("load external mirror destination: %w", err)
		}
		destination, _ = record["remote_url"].(string)
		token, _ = record["token"].(string)
	} else if (c.forge != "github" && c.forge != "gitlab") || !validRepository(c.target) {
		return errors.New("invalid catalog mirror destination")
	}
	expected, err := url.Parse(destination)
	if err != nil || expected.Scheme != "https" || expected.Host == "" || expected.User != nil ||
		expected.RawPath != "" || expected.RawQuery != "" || expected.ForceQuery || expected.Fragment != "" ||
		!strings.HasSuffix(expected.Path, ".git") || path.Clean(expected.Path) != expected.Path {
		return errors.New("invalid HTTPS mirror destination")
	}
	endpoint := c.host + "/api/v1/repos/" + c.repository + "/push_mirrors"
	var inventory []pushMirror
	header, err := c.request(ctx, client, http.MethodGet, endpoint+"?limit=50&page=1", nil, &inventory, http.StatusOK)
	if err != nil {
		return err
	}
	total := len(inventory)
	if value := header.Get("X-Total-Count"); value != "" {
		total, err = strconv.Atoi(value)
		if err != nil {
			return errors.New("invalid mirror inventory count")
		}
	}
	if len(inventory) >= 50 || total != len(inventory) || strings.Contains(header.Get("Link"), `rel="next"`) {
		return errors.New("incomplete mirror inventory")
	}
	var current *pushMirror
	for _, entry := range inventory {
		remote, err := url.Parse(entry.Address)
		sameDestination := err == nil && remote.Hostname() == expected.Hostname() &&
			strings.TrimSuffix(remote.Path, ".git") == strings.TrimSuffix(expected.Path, ".git")
		if !sameDestination {
			continue
		}
		if current != nil {
			return errors.New("multiple mirrors for this destination")
		}
		if entry.Address != destination || entry.Key != "" || !entry.Sync ||
			entry.Interval != "8h0m0s" || !remoteNamePattern.MatchString(entry.Name) {
			return errors.New("unexpected mirror for this destination")
		}
		current = &entry
	}

	if c.remove {
		if current != nil {
			if _, err := c.request(ctx, client, http.MethodDelete, endpoint+"/"+current.Name, nil, nil, http.StatusNoContent); err != nil {
				return fmt.Errorf("remove mirror %q: %w", current.Name, err)
			}
			fmt.Printf("Removed native HTTPS mirror for %s.\n", c.repository)
		}
		return nil
	}

	trunk, releasePattern, separated := strings.Cut(c.branchFilter, ",")
	releaseNamespace, wildcard := strings.CutSuffix(releasePattern, "/*")
	if !separated || !wildcard || trunk == "" || releaseNamespace == "" ||
		strings.ContainsAny(trunk+releaseNamespace, ",*: \t\r\n") {
		return errors.New("mirror branch filter must contain a trunk and a release namespace wildcard")
	}
	if current == nil || current.Filter != c.branchFilter {
		sourceRefs, err := refs(ctx, c.host+"/"+c.repository+".git", "", "")
		if err != nil {
			return fmt.Errorf("check source refs: %w", err)
		}
		destinationRefs, err := refs(ctx, destination, c.username, token)
		if err != nil {
			return fmt.Errorf("check destination refs: %w", err)
		}
		if external {
			ref := "refs/heads/" + trunk
			source, dest := sourceRefs[ref], destinationRefs[ref]
			if source != dest && objectIDPattern.MatchString(source) && objectIDPattern.MatchString(dest) {
				var comparison struct {
					TotalCommits *int `json:"total_commits"`
				}
				compareURL := c.host + "/api/v1/repos/" + c.repository + "/compare/" + source + "..." + dest + "?files=false&verification=false"
				if _, err := c.request(ctx, client, http.MethodGet, compareURL, nil, &comparison, http.StatusOK); err != nil {
					return fmt.Errorf("compare destination trunk with source: %w", err)
				}
				// There are no commits reachable from the destination but not the source.
				if comparison.TotalCommits != nil && *comparison.TotalCommits == 0 {
					delete(destinationRefs, ref)
				}
			}
		}
		if err := verifyRefs(sourceRefs, destinationRefs, trunk); err != nil {
			return err
		}
		if c.username == "" {
			return errors.New("mirror username is missing")
		}
		if !external {
			record, err := readMirrorRecord(ctx, c.vaultPath, true)
			if err != nil {
				return fmt.Errorf("load catalog mirror credential: %w", err)
			}
			token, _ = record["token"].(string)
		}
		if current != nil {
			if _, err := c.request(ctx, client, http.MethodDelete, endpoint+"/"+current.Name, nil, nil, http.StatusNoContent); err != nil {
				return fmt.Errorf("remove mirror %q before recreating it: %w", current.Name, err)
			}
		}
		var created pushMirror
		_, err = c.request(ctx, client, http.MethodPost, endpoint, map[string]any{
			"remote_address": destination, "remote_username": c.username, "remote_password": token,
			"interval": "8h0m0s", "sync_on_commit": true, "use_ssh": false, "branch_filter": c.branchFilter,
		}, &created, http.StatusOK)
		if err != nil {
			return fmt.Errorf("create filtered HTTPS mirror: %w", err)
		}
		if !remoteNamePattern.MatchString(created.Name) || created.Address != destination || created.Key != "" ||
			created.Interval != "8h0m0s" || !created.Sync || created.Filter != c.branchFilter {
			return errors.New("unexpected created mirror configuration")
		}
	}
	fmt.Printf("Verified native HTTPS mirror for %s.\n", c.repository)
	return nil
}

func (c mirrorConfig) request(ctx context.Context, client *http.Client, method, endpoint string, payload map[string]any, result any, want int) (http.Header, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, errors.New("encode mirror request")
		}
		body = bytes.NewReader(raw)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, errors.New("invalid Forgejo request")
	}
	request.Header.Set("Authorization", "token "+c.apiToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%s Forgejo mirror request failed", method)
	}
	defer response.Body.Close()
	if response.StatusCode != want {
		return nil, fmt.Errorf("%s Forgejo mirror returned HTTP %d", method, response.StatusCode)
	}
	if result != nil && json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(result) != nil {
		return nil, errors.New("invalid Forgejo mirror response")
	}
	return response.Header, nil
}

func refs(ctx context.Context, remote, username, token string) (map[string]string, error) {
	args := []string{"-c", "credential.helper="}
	if token != "" {
		args = append(args, "-c", "http.followRedirects=false")
	}
	args = append(args, "ls-remote", "--refs", remote, "refs/heads/*", "refs/tags/*")
	git := exec.CommandContext(ctx, "git", args...)
	git.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if token != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + token))
		git.Env = append(git.Env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http."+remote+".extraHeader",
			"GIT_CONFIG_VALUE_0=Authorization: Basic "+auth)
	}
	output, err := git.Output()
	if err != nil {
		return nil, errors.New("could not read remote refs")
	}
	refs := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, errors.New("invalid remote ref response")
		}
		refs[fields[1]] = fields[0]
	}
	return refs, nil
}

func verifyRefs(source, destination map[string]string, trunk string) error {
	if _, present := source["refs/heads/"+trunk]; !present {
		return fmt.Errorf("source does not advertise the configured trunk %q", trunk)
	}
	var mismatches []string
	for ref, oid := range destination {
		if source[ref] != oid {
			mismatches = append(mismatches, ref)
		}
	}
	if len(mismatches) > 0 {
		sort.Strings(mismatches)
		return fmt.Errorf("native activation would change destination history; reconcile refs: %s", strings.Join(mismatches, ", "))
	}
	return nil
}

// readMirrorRecord reads a Vault destination, validating its token for creation.
func readMirrorRecord(ctx context.Context, path string, requireToken bool) (map[string]any, error) {
	address, err := url.Parse(os.Getenv("VAULT_ADDR"))
	if err != nil || address.Scheme != "https" || address.Host == "" || address.User != nil ||
		path == "" || os.Getenv("VAULT_TOKEN") == "" {
		return nil, errors.New("invalid Vault configuration")
	}
	if value := os.Getenv("VAULT_SKIP_VERIFY"); value != "" && value != "false" && value != "0" {
		return nil, errors.New("Vault certificate verification must be enabled")
	}
	config := vault.DefaultConfig()
	config.DisableRedirects = true
	config.HttpClient.CheckRedirect = rejectRedirect
	client, err := vault.NewClient(config)
	if err != nil {
		return nil, errors.New("configure Vault client")
	}
	client.SetMaxRetries(0)
	record, err := client.KVv2("secrets").Get(ctx, path)
	if err != nil {
		return nil, errors.New("read mirror record from Vault")
	}
	token, _ := record.Data["token"].(string)
	if requireToken && (token == "" || strings.ContainsAny(token, "\r\n")) {
		return nil, errors.New("missing or invalid mirror token")
	}
	return record.Data, nil
}
