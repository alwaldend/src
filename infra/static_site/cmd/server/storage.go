package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/auth/bearer"
	"golang.org/x/crypto/acme/autocert"
)

// bucketNames is shared with the hosting Terraform root.
//
//go:embed buckets.json
var bucketNames []byte

// storage uses the VM identity for every bucket.
type storage struct {
	// client authorizes Object Storage requests with the guest IAM token.
	client *s3.Client
	// buckets separates the public files from private configuration and keys.
	buckets struct {
		// Config contains the startup document.
		Config string
		// Content holds the objects available to visitors.
		Content string
		// State is the sole writable bucket.
		State string
	}
}

// iamClient supplies the VM service account token to Object Storage.
type iamClient struct {
	// client refuses redirects, including those from metadata.
	client *http.Client
	// tokens serializes refreshes across concurrent requests.
	tokens *bearer.TokenCache
}

// Do authorizes the request without exposing the token to callers.
func (c iamClient) Do(req *http.Request) (*http.Response, error) {
	token, err := c.tokens.RetrieveBearerToken(req.Context())
	if err != nil {
		return nil, fmt.Errorf("read VM identity: %w", err)
	}
	signed := req.Clone(req.Context())
	signed.Header.Set("Authorization", "Bearer "+token.Value)
	return c.client.Do(signed)
}

// metadataStatus reports only a status code, never the metadata response.
type metadataStatus int

// Error describes a failed metadata request.
func (e metadataStatus) Error() string { return fmt.Sprintf("metadata HTTP %d", int(e)) }

// HTTPStatusCode exposes the status to the diagnostic formatter.
func (e metadataStatus) HTTPStatusCode() int { return int(e) }

// serviceToken fetches an IAM token using Yandex's GCE-compatible metadata endpoint.
func serviceToken(ctx context.Context, client *http.Client, base string) (bearer.Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/computeMetadata/v1/instance/service-accounts/default/token", nil)
	if err != nil {
		return bearer.Token{}, fmt.Errorf("prepare metadata request: %w", err)
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := client.Do(req)
	if err != nil {
		return bearer.Token{}, fmt.Errorf("contact metadata service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bearer.Token{}, metadataStatus(resp.StatusCode)
	}
	var response struct {
		Token string `json:"access_token"`
		Type  string `json:"token_type"`
		TTL   int64  `json:"expires_in"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&response) != nil || response.Token == "" || !strings.EqualFold(response.Type, "Bearer") || response.TTL <= 0 || response.TTL > 86400 {
		return bearer.Token{}, errors.New("invalid VM service account response")
	}
	return bearer.Token{Value: response.Token, CanExpire: true, Expires: time.Now().Add(time.Duration(response.TTL) * time.Second)}, nil
}

// newStorage uses only the attached service account, with no static key fallback.
func newStorage(metadataURL, endpoint string) *storage {
	httpClient := &http.Client{
		Timeout:       2 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	tokens := bearer.NewTokenCache(bearer.TokenProviderFunc(func(ctx context.Context) (bearer.Token, error) {
		return serviceToken(ctx, httpClient, metadataURL)
	}), func(o *bearer.TokenCacheOptions) {
		o.RefreshBeforeExpires = time.Minute
		o.DisableAsyncRefresh = true
		o.RetrieveBearerTokenTimeout = 5 * time.Second
	})
	store := &storage{
		client: s3.New(s3.Options{
			BaseEndpoint:               aws.String(endpoint),
			Region:                     "ru-central1",
			UsePathStyle:               true,
			HTTPClient:                 iamClient{client: httpClient, tokens: tokens},
			Credentials:                aws.AnonymousCredentials{},
			RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		}),
	}
	if err := json.Unmarshal(bucketNames, &store.buckets); err != nil {
		panic("invalid embedded bucket names")
	}
	return store
}

// label accepts a canonical ASCII DNS label.
var label = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// loadSites validates the entire hostname allowlist before enabling any listener.
func (s *storage) loadSites(ctx context.Context) (sites, error) {
	var config struct {
		Sites     []string
		Redirects map[string]string
		Cache     *cacheConfig
	}
	if err := s.readJSON(ctx, s.buckets.Config, "config.json", 16<<10, &config); err != nil {
		return nil, err
	}
	if len(config.Sites) == 0 {
		return nil, errors.New("empty site list")
	}
	files, err := newFileCache(config.Cache)
	if err != nil {
		return nil, err
	}
	handler := make(sites, len(config.Sites)+len(config.Redirects))
	add := func(host string, entry *site) error {
		if len(host) > 253 || !strings.Contains(host, ".") || net.ParseIP(host) != nil || handler[host] != nil {
			return errors.New("expected a unique DNS name")
		}
		for part := range strings.SplitSeq(host, ".") {
			if !label.MatchString(part) {
				return errors.New("invalid DNS label")
			}
		}
		handler[host] = entry
		return nil
	}
	for _, host := range config.Sites {
		if err := add(host, &site{store: s, files: files, root: "sites/" + host + "/"}); err != nil {
			return nil, err
		}
	}
	for alias, target := range config.Redirects {
		if handler[target] == nil || handler[target].redirect != "" {
			return nil, errors.New("redirect target must be a site")
		}
		if err := add(alias, &site{redirect: target}); err != nil {
			return nil, err
		}
	}
	return handler, nil
}

// storageDiagnostic reports SDK operations and failure types without URLs, bodies or credentials.
func storageDiagnostic(err error) string {
	var parts []string
	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		switch e := cause.(type) {
		case *smithy.OperationError:
			parts = append(parts, e.ServiceID+"."+e.OperationName)
		case interface{ HTTPStatusCode() int }:
			parts = append(parts, fmt.Sprintf("HTTP %d", e.HTTPStatusCode()))
		case smithy.APIError:
			switch e.ErrorCode() {
			case "NoSuchKey", "NoSuchBucket", "AccessDenied", "ExpiredToken", "InvalidAccessKeyId", "SignatureDoesNotMatch", "RequestTimeTooSkewed", "InvalidToken", "InvalidRequest", "KMSAccessDeniedException":
				parts = append(parts, e.ErrorCode())
			}
		case syscall.Errno:
			parts = append(parts, fmt.Sprintf("errno %d", int(e)))
		}
		if errors.Unwrap(cause) == nil {
			parts = append(parts, fmt.Sprintf("%T", cause))
		}
	}
	return strings.Join(parts, " ")
}

// missingKey excludes bucket, authorization and transport failures.
func missingKey(err error) bool {
	var api smithy.APIError
	return errors.As(err, &api) && api.ErrorCode() == "NoSuchKey"
}

// readJSON rejects extra fields and trailing values in the site list and release pointers.
func (s *storage) readJSON(ctx context.Context, bucket, key string, limit int64, out any) error {
	data, err := s.read(ctx, bucket, key, limit)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(out) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("invalid site metadata")
	}
	return nil
}

// read limits buffered reads of configuration and certificate material.
func (s *storage) read(ctx context.Context, bucket, key string, limit int64) ([]byte, error) {
	obj, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, fmt.Errorf("fetch object: %w", err)
	}
	defer obj.Body.Close()
	data, err := io.ReadAll(io.LimitReader(obj.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read object: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, errors.New("object exceeds size limit")
	}
	return data, nil
}

// Get loads a certificate, account key or challenge from the ACME cache.
func (s *storage) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := s.read(ctx, s.buckets.State, "acme/"+key, 1<<20)
	if missingKey(err) {
		return nil, autocert.ErrCacheMiss
	}
	return data, err
}

// Put persists ACME material so restarts can reuse issued certificates.
func (s *storage) Put(ctx context.Context, key string, data []byte) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.buckets.State, Key: aws.String("acme/" + key), Body: bytes.NewReader(data)})
	if err != nil {
		return fmt.Errorf("save ACME state: %w", err)
	}
	return nil
}

// Delete removes an expired or invalid cache entry.
func (s *storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.buckets.State, Key: aws.String("acme/" + key)})
	if err != nil && !missingKey(err) {
		return fmt.Errorf("delete ACME state: %w", err)
	}
	return nil
}
