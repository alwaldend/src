package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// sshKey is the GitLab user SSH key API representation used by enrollment.
type sshKey struct {
	// Title identifies the key in GitLab.
	Title string `json:"title"`
	// Key holds the OpenSSH public key.
	Key string `json:"key"`
	// Usage limits the operations that GitLab permits for the key.
	Usage string `json:"usage_type"`
}

// request sends an authenticated HTTPS request without following redirects.
func request(client *http.Client, method, endpoint, token string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("construct GitLab SSH key request: %w", err)
	}
	if req.URL.Scheme != "https" || req.URL.Host == "" || req.URL.User != nil {
		return nil, errors.New("GitLab SSH key endpoint must be an HTTPS URL without user info")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request GitLab SSH keys: %w", err)
	}
	return response, nil
}

// newClient bounds requests and prevents credential forwarding.
func newClient() *http.Client {
	return &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// existingKey finds the configured key by public key material and checks its usage.
func existingKey(client *http.Client, endpoint, token string, key sshKey) (bool, error) {
	response, err := request(client, http.MethodGet, endpoint+"?per_page=100", token, nil)
	if err != nil {
		return false, fmt.Errorf("list keys before enrollment: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("list GitLab SSH keys: HTTP %d", response.StatusCode)
	}
	var keys []sshKey
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&keys); err != nil {
		return false, fmt.Errorf("decode GitLab SSH key inventory: %w", err)
	}
	for _, existing := range keys {
		fields := strings.Fields(existing.Key)
		if len(fields) < 2 || strings.Join(fields[:2], " ") != key.Key {
			continue
		}
		if existing.Usage != key.Usage {
			return false, errors.New("matching GitLab key exists with a different usage scope")
		}
		return true, nil
	}
	if response.Header.Get("X-Next-Page") != "" || len(keys) >= 100 {
		return false, errors.New("cannot establish key absence in a paginated GitLab inventory")
	}
	return false, nil
}

// run enrolls the configured key once and verifies the returned usage scope.
func run() error {
	fields := strings.Fields(os.Getenv("GITLAB_SIGNING_PUBLIC_KEY"))
	title := strings.TrimSpace(os.Getenv("GITLAB_SIGNING_KEY_TITLE"))
	token := os.Getenv("GITLAB_TOKEN")
	apiURL := os.Getenv("GITLAB_API_URL")
	if len(fields) < 2 || title == "" || token == "" || apiURL == "" {
		return errors.New("GitLab API URL, token, key title, and public key are required")
	}
	key := sshKey{Title: title, Key: strings.Join(fields[:2], " "), Usage: "signing"}
	endpoint := strings.TrimRight(apiURL, "/") + "/user/keys"
	client := newClient()
	found, err := existingKey(client, endpoint, token, key)
	if err != nil {
		return fmt.Errorf("verify existing GitLab signing key: %w", err)
	}
	if found {
		return nil
	}
	body, err := json.Marshal(key)
	if err != nil {
		return fmt.Errorf("encode GitLab signing key: %w", err)
	}
	response, err := request(client, http.MethodPost, endpoint, token, body)
	if err != nil {
		return fmt.Errorf("enroll GitLab signing key: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf("enroll GitLab signing key: HTTP %d", response.StatusCode)
	}
	var created sshKey
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&created); err != nil {
		return fmt.Errorf("verify created GitLab signing key: %w", err)
	}
	if created.Usage != key.Usage {
		return errors.New("GitLab returned an unexpected GitLab signing key usage scope")
	}
	return nil
}

// main reports enrollment failure without displaying credentials or API bodies.
func main() {
	if len(os.Args) != 2 || os.Args[1] != "ensure" {
		fmt.Fprintln(os.Stderr, "Usage: signing_key ensure")
		os.Exit(2)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
