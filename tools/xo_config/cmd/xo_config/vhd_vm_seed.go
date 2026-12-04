package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/vault/api"
	"github.com/nanovms/ops/fs"
)

// openStateVHD opens a supplied image or creates a private labeled TFS seed on demand.
func openStateVHD() (*os.File, func(), error) {
	if image := os.Getenv("XO_VM_STATE_IMAGE"); image != "" {
		file, err := checkedImage(image, os.Getenv("XO_VM_STATE_SHA256"), "vhd")
		if err != nil {
			return nil, nil, fmt.Errorf("verify state VHD: %w", err)
		}
		return file, func() { _ = file.Close() }, nil
	}

	label, markerFile := os.Getenv("XO_VM_STATE_LABEL"), os.Getenv("XO_VM_STATE_MARKER_FILE")
	if label == "" || markerFile == "" || filepath.Base(markerFile) != markerFile || markerFile == "." || markerFile == ".." {
		return nil, nil, errors.New("a TFS label and a marker basename are required to build the state disk")
	}
	work, err := os.MkdirTemp(os.Getenv("XO_VM_STATE_TMPDIR"), "tfs-state-")
	if err != nil {
		return nil, nil, fmt.Errorf("create private TFS staging directory: %w", err)
	}
	succeeded := false
	defer func() {
		if !succeeded {
			_ = os.RemoveAll(work)
		}
	}()
	seed := filepath.Join(work, "seed")
	if err := os.Mkdir(seed, 0o700); err != nil {
		return nil, nil, fmt.Errorf("create state disk content directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(seed, markerFile), []byte(os.Getenv("XO_VM_STATE_MARKER")), 0o600); err != nil {
		return nil, nil, fmt.Errorf("write state disk marker: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if path := os.Getenv("XO_VM_EAB_PATH"); path != "" {
		if err := seedACMEEnrollment(ctx, path, seed); err != nil {
			return nil, nil, fmt.Errorf("seed Vault ACME enrollment: %w", err)
		}
	}
	manifest := fs.NewManifest("")
	if err := manifest.AddRelativeDirectory(seed); err != nil {
		return nil, nil, fmt.Errorf("prepare TFS manifest: %w", err)
	}
	build := fs.NewMkfsCommand(manifest, false)
	raw, vhd := filepath.Join(work, "state.raw"), filepath.Join(work, "state.vhd")
	build.SetFileSystemPath(raw)
	build.SetLabel(label)
	if err := build.SetFileSystemSize("64m"); err != nil {
		return nil, nil, fmt.Errorf("set TFS volume size: %w", err)
	}
	if err := build.Execute(); err != nil {
		return nil, nil, fmt.Errorf("build TFS volume: %w", err)
	}
	if err := writeVerifiedVHD(ctx, "raw", raw, vhd); err != nil {
		return nil, nil, fmt.Errorf("prepare TFS volume VHD: %w", err)
	}
	file, err := os.Open(vhd)
	if err != nil {
		return nil, nil, fmt.Errorf("open generated VHD: %w", err)
	}
	succeeded = true
	return file, func() {
		_ = file.Close()
		_ = os.RemoveAll(work)
	}, nil
}

// vmVaultClient authenticates through the caller's scoped Vault environment.
func vmVaultClient() (*api.Client, error) {
	config := api.DefaultConfig()
	if config.Error != nil {
		return nil, errors.New("invalid configured Vault client")
	}
	client, err := api.NewClient(config)
	if err != nil {
		return nil, errors.New("initialize configured Vault client")
	}
	token := os.Getenv("VAULT_TOKEN")
	if token == "" {
		return nil, errors.New("the scoped Vault token is absent")
	}
	client.SetToken(token)
	return client, nil
}

// withVMOperationLock serializes infrastructure and image changes on one VM.
func withVMOperationLock(operation string, run func() error) error {
	path := os.Getenv("XO_VM_LOCK_PATH")
	if path == "" {
		return errors.New("XO_VM_LOCK_PATH is required")
	}
	client, err := vmVaultClient()
	if err != nil {
		return fmt.Errorf("authenticate VM operation lock: %w", err)
	}
	kv := client.KVv2("secrets")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	previous, err := kv.Get(ctx, path)
	version := 0
	if err == nil {
		if len(previous.Data) != 0 {
			return errors.New("a VM operation already holds the Vault lock")
		}
		if previous.VersionMetadata == nil {
			return errors.New("Vault VM lock has no version")
		}
		version = previous.VersionMetadata.Version
	} else if !errors.Is(err, api.ErrSecretNotFound) {
		return errors.New("read VM operation lock from Vault")
	}
	owner, err := kv.Put(ctx, path, map[string]any{"operation": operation}, api.WithCheckAndSet(version))
	if err != nil || owner == nil || owner.VersionMetadata == nil {
		return errors.New("acquire VM operation lock in Vault")
	}
	operationErr := run()
	releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer releaseCancel()
	if _, err := kv.Put(releaseCtx, path, map[string]any{}, api.WithCheckAndSet(owner.VersionMetadata.Version)); err != nil {
		return errors.Join(operationErr, errors.New("release VM operation lock in Vault"))
	}
	return operationErr
}

// seedACMEEnrollment requests the configured one-time EAB binding and stores it in the private seed.
func seedACMEEnrollment(ctx context.Context, path, seed string) error {
	client, err := vmVaultClient()
	if err != nil {
		return fmt.Errorf("authenticate ACME enrollment: %w", err)
	}
	reply, err := client.Logical().WriteWithContext(ctx, path, map[string]any{})
	if err != nil || reply == nil {
		return errors.New("Vault did not issue an ACME binding for the configured path")
	}
	id, haveID := reply.Data["id"].(string)
	key, haveKey := reply.Data["key"].(string)
	if !haveID || !haveKey || id == "" || key == "" {
		return errors.New("Vault returned an incomplete ACME binding")
	}
	data, err := json.Marshal(map[string]string{"id": id, "key": key})
	if err != nil {
		return fmt.Errorf("encode ACME binding: %w", err)
	}
	if err := os.WriteFile(filepath.Join(seed, "acme-enrollment.json"), data, 0o600); err != nil {
		return fmt.Errorf("write private ACME bootstrap file: %w", err)
	}
	return nil
}
