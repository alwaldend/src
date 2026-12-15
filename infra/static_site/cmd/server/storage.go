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
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials/ec2rolecreds"
	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"golang.org/x/crypto/acme/autocert"
)

// bucketNames is shared with the hosting Terraform root.
//
//go:embed buckets.json
var bucketNames []byte

// storage uses the VM identity for every bucket.
type storage struct {
	// client signs all Object Storage requests.
	client *s3.Client
	// credentials refresh before the session expires.
	credentials *aws.CredentialsCache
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

// newStorage uses only the instance role, with no fallback to IMDSv1 or static keys.
func newStorage(metadataURL, endpoint string) *storage {
	httpClient := &http.Client{
		Timeout:       2 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	metadata := imds.New(imds.Options{Endpoint: metadataURL, EnableFallback: aws.FalseTernary, HTTPClient: httpClient})
	role := ec2rolecreds.New(func(o *ec2rolecreds.Options) { o.Client = metadata })
	credentials := aws.NewCredentialsCache(role, func(o *aws.CredentialsCacheOptions) { o.ExpiryWindow = time.Minute })
	store := &storage{
		credentials: credentials,
		client: s3.New(s3.Options{
			BaseEndpoint:               aws.String(endpoint),
			Region:                     "ru-central1",
			UsePathStyle:               true,
			HTTPClient:                 httpClient,
			Credentials:                credentials,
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
		Sites []string
		Cache *cacheConfig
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
	handler := make(sites, len(config.Sites))
	for _, host := range config.Sites {
		if len(host) > 253 || !strings.Contains(host, ".") || net.ParseIP(host) != nil || handler[host] != nil {
			return nil, errors.New("expected a unique DNS name")
		}
		for part := range strings.SplitSeq(host, ".") {
			if !label.MatchString(part) {
				return nil, errors.New("invalid DNS label")
			}
		}
		handler[host] = &site{store: s, files: files, root: "sites/" + host + "/"}
	}
	return handler, nil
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
