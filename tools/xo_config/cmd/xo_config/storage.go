package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// storageObject contains only fields needed to identify storage and attachments.
type storageObject struct {
	// ID is the XO object's stable identifier.
	ID string `json:"id"`
	// Type distinguishes hosts, repositories, VMs and disk objects.
	Type string `json:"type"`
	// Name is the human-readable inventory selector.
	Name string `json:"name_label"`
	// Description carries the bootstrap ownership marker.
	Description string `json:"name_description"`
	// Pool identifies the physical XCP-ng pool.
	Pool string `json:"$pool"`
	// SRType identifies the storage driver.
	SRType string `json:"SR_type"`
	// Shared reports whether the repository is shared by pool hosts.
	Shared bool `json:"shared"`
}

// storageInventory reads inventory without exposing credential-bearing objects.
func storageInventory(r *rpc) (map[string]storageObject, error) {
	var objects map[string]storageObject
	if err := r.call("xo.getAllObjects", map[string]any{}, &objects); err != nil {
		return nil, fmt.Errorf("read storage inventory: %w", err)
	}
	return objects, nil
}

// namedStorageObject requires an unambiguous named object, allowing absence.
func namedStorageObject(objects map[string]storageObject, kind, name string) (*storageObject, error) {
	var found *storageObject
	for _, object := range objects {
		if object.Type != kind || object.Name != name {
			continue
		}
		if found != nil {
			return nil, errors.New("multiple storage inventory objects match the configured selector")
		}
		copy := object
		found = &copy
	}
	if found != nil && found.ID == "" {
		return nil, errors.New("selected storage inventory object has no ID")
	}
	return found, nil
}

// smbRepository identifies the physical pool and the provisioner's ownership marker.
type smbRepository struct {
	// name is the Xen Orchestra storage repository label.
	name string
	// pool is the expected pool ID.
	pool string
	// share is the SMB UNC path.
	share string
	// user is the hypervisor's SMB account name.
	user string
}

// marker identifies the repository's owner and backing export.
func (s smbRepository) marker() string {
	return "Managed by infra/xcp_ng/tf: " + s.share + " (" + s.user + ")"
}

// verify rejects storage whose type, pool, ownership or creation ID differs.
func (s smbRepository) verify(sr *storageObject, createdID string) error {
	if sr.SRType != "smb" || !sr.Shared || sr.Pool != s.pool || sr.Description != s.marker() || (createdID != "" && sr.ID != createdID) {
		return errors.New("SMB repository conflicts with its expected type, pool, ownership or creation identity")
	}
	return nil
}

// ensureCacheStorageFromEnv provisions the runner cache repository from the environment.
func ensureCacheStorageFromEnv(r *rpc, out io.Writer) error {
	repository := smbRepository{
		name: os.Getenv("XO_CACHE_SR"), share: os.Getenv("XO_CACHE_SMB_SHARE"), user: os.Getenv("XO_CACHE_SMB_USER"),
	}
	if err := ensureSmbStorage(r, out, repository, os.Getenv("XO_CACHE_HOST"), os.Getenv("XO_CACHE_SMB_PASSWORD")); err != nil {
		return fmt.Errorf("ensure runner cache repository: %w", err)
	}
	return nil
}

// ensureSmbStorageFromEnv provisions an AppRole repository from the environment.
func ensureSmbStorageFromEnv(r *rpc, out io.Writer) error {
	repository := smbRepository{
		name: os.Getenv("XO_SMB_SR"), pool: os.Getenv("XO_SMB_POOL"), share: os.Getenv("XO_SMB_SHARE"), user: os.Getenv("XO_SMB_USER"),
	}
	if repository.pool == "" {
		return errors.New("XO_SMB_POOL is required")
	}
	if err := ensureSmbStorage(r, out, repository, os.Getenv("XO_SMB_HOST"), os.Getenv("XO_SMB_PASSWORD")); err != nil {
		return fmt.Errorf("ensure AppRole repository: %w", err)
	}
	return nil
}

// ensureSmbStorage creates absent storage and preserves matching owned storage.
// Terraform's backend lock serializes callers; this command does not lock XO.
func ensureSmbStorage(r *rpc, out io.Writer, repository smbRepository, hostName, password string) error {
	if hostName == "" || repository.name == "" || !strings.HasPrefix(repository.share, "//") || repository.user == "" || password == "" {
		return errors.New("host, repository name, and SMB share, user and password are required")
	}
	objects, err := storageInventory(r)
	if err != nil {
		return fmt.Errorf("inspect SMB repository: %w", err)
	}
	host, err := namedStorageObject(objects, "host", hostName)
	if err != nil {
		return fmt.Errorf("select storage host: %w", err)
	}
	if host == nil || host.Pool == "" || (repository.pool != "" && host.Pool != repository.pool) {
		return errors.New("storage host is absent or does not belong to the expected pool")
	}
	repository.pool = host.Pool

	sr, err := namedStorageObject(objects, "SR", repository.name)
	if err != nil {
		return fmt.Errorf("select SMB repository: %w", err)
	}
	createdID := ""
	if sr == nil {
		if err := r.call("sr.createSmb", map[string]any{
			"host": host.ID, "nameLabel": repository.name, "nameDescription": repository.marker(),
			"server": repository.share, "user": repository.user, "password": password,
		}, &createdID); err != nil {
			// A failed response can follow a successful create. Never create twice
			// in one invocation; the next authorized run rediscovers owned storage.
			return fmt.Errorf("create SMB repository; inspect before retrying: %w", err)
		}
		if createdID == "" {
			return errors.New("SMB repository creation returned no ID")
		}
	}
	for attempt := 0; attempt < 20; attempt++ {
		if sr != nil {
			if err := repository.verify(sr, createdID); err != nil {
				return fmt.Errorf("verify SMB repository: %w", err)
			}
			if err := json.NewEncoder(out).Encode(map[string]string{"id": sr.ID, "name": sr.Name}); err != nil {
				return fmt.Errorf("write SMB repository result: %w", err)
			}
			return nil
		}
		objects, err = storageInventory(r)
		if err != nil {
			return fmt.Errorf("verify SMB repository: %w", err)
		}
		sr, err = namedStorageObject(objects, "SR", repository.name)
		if err != nil {
			return fmt.Errorf("verify unique SMB repository: %w", err)
		}
		if sr == nil {
			time.Sleep(500 * time.Millisecond)
		}
	}
	return errors.New("SMB repository did not appear within the bounded verification window")
}

// externalSmbStorage returns a verified repository ID through Terraform's read-only external protocol.
func externalSmbStorage(ctx context.Context, in io.Reader, out io.Writer) error {
	var query map[string]string
	if err := json.NewDecoder(io.LimitReader(in, 1<<16)).Decode(&query); err != nil {
		return errors.New("invalid SMB repository query")
	}
	repository := smbRepository{name: query["name"], pool: query["pool"], share: query["share"], user: os.Getenv("XO_SMB_USER")}
	if repository.name == "" || repository.pool == "" || !strings.HasPrefix(repository.share, "//") || repository.user == "" ||
		(query["insecure"] != "true" && query["insecure"] != "false") {
		return errors.New("missing SMB repository identity or invalid TLS mode")
	}
	r, err := connect(ctx, query["url"], os.Getenv("XOA_TOKEN"), query["insecure"] == "true")
	if err != nil {
		return fmt.Errorf("connect to XO for SMB repository lookup: %w", err)
	}
	defer r.conn.Close()
	objects, err := storageInventory(r)
	if err != nil {
		return fmt.Errorf("inspect SMB repositories: %w", err)
	}
	sr, err := namedStorageObject(objects, "SR", repository.name)
	if err != nil {
		return fmt.Errorf("select SMB repository: %w", err)
	}
	if sr == nil {
		return errors.New("expected SMB repository is absent")
	}
	if err := repository.verify(sr, ""); err != nil {
		return fmt.Errorf("verify SMB repository: %w", err)
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"id": sr.ID}); err != nil {
		return fmt.Errorf("write SMB repository ID: %w", err)
	}
	return nil
}
