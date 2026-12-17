package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// releaseID permits a single object-key segment below the site's releases prefix.
var releaseID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

// site tracks the verified release of a single configured hostname.
type site struct {
	// redirect is the canonical site for an alias. Aliases have no releases of their own.
	redirect string
	// store reads objects with the guest identity.
	store *storage
	// files points to the optional cache shared by the configured sites.
	files *fileCache
	// root is fixed at startup and never taken from a request or release pointer.
	root string
	// active is nil until the first readable release, then swaps between requests.
	active atomic.Pointer[string]
}

// watch polls independently so a slow or unavailable site cannot block its peers.
func (s *site) watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.refresh(ctx); err != nil {
			log.Printf("static-site: release check failed (%s), retrying", storageDiagnostic(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// refresh promotes a release only after verifying its index with the guest credentials.
func (s *site) refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var pointer struct{ Release string }
	bucket := s.store.buckets.Content
	if err := s.store.readJSON(ctx, bucket, s.root+"current.json", 4096, &pointer); err != nil {
		return err
	}
	if !releaseID.MatchString(pointer.Release) {
		return errors.New("invalid release ID")
	}
	prefix := s.root + "releases/" + pointer.Release + "/"
	if old := s.active.Load(); old != nil && *old == prefix {
		return nil
	}
	index := prefix + "index.html"
	if _, err := s.store.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &index}); err != nil {
		return fmt.Errorf("check release index: %w", err)
	}
	s.active.Store(&prefix)
	log.Print("static-site: release activated")
	return nil
}
