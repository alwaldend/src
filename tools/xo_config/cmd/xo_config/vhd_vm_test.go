package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// TestPublishAndEnsureImageVM exercises release and rollout against one XO inventory.
func TestPublishAndEnsureImageVM(t *testing.T) {
	name, sr := "site.example", "sr"
	t.Setenv("XO_VM_NAME", name)
	t.Setenv("XO_VM_SR", sr)
	t.Setenv("XO_VM_SR_NAME", "site disks")
	t.Setenv("XO_VM_TEMPLATE", "template")
	t.Setenv("XO_VM_NETWORK", "network")
	t.Setenv("XO_VM_RESOURCE_SET", "resource-set")
	statePath, stateDigest := writeVMTestVHD(t, 1)
	t.Setenv("XO_VM_STATE_IMAGE", statePath)
	t.Setenv("XO_VM_STATE_SHA256", stateDigest)
	firstImage, firstDigest := writeVMTestVHD(t, 2)
	secondImage, secondDigest := writeVMTestVHD(t, 3)
	objects := map[string]templateObject{
		"sr":       {ID: sr, Type: "SR", Pool: "pool", Name: "site disks"},
		"template": {ID: "template", Type: "VM-template", Pool: "pool"},
		"network":  {ID: "network", Type: "network", Pool: "pool"},
	}
	var mu sync.Mutex
	var operations []string
	var incoming templateObject
	nextDisk := 0
	r := fakeRPC(t, func(method string, raw json.RawMessage) (any, any) {
		mu.Lock()
		defer mu.Unlock()
		if method == "xo.getAllObjects" {
			copy := make(map[string]templateObject, len(objects))
			for id, object := range objects {
				copy[id] = object
			}
			return copy, nil
		}
		operations = append(operations, method)
		var params struct {
			ID              string `json:"id"`
			Name            string `json:"name"`
			Description     string `json:"description"`
			NameLabel       string `json:"name_label"`
			NameDescription string `json:"name_description"`
			Position        string `json:"position"`
			VDI             string `json:"vdi"`
			Bootable        bool   `json:"bootable"`
			BootAfterCreate bool   `json:"bootAfterCreate"`
		}
		if err := json.Unmarshal(raw, &params); err != nil {
			t.Errorf("decode %s: %v", method, err)
			return nil, map[string]string{"message": "invalid parameters"}
		}
		vm := objects["vm"]
		switch method {
		case "disk.import":
			incoming = templateObject{Type: "VDI", Name: params.Name, SR: sr, Description: params.Description}
			return map[string]string{"$sendTo": "/upload"}, nil
		case "vm.create":
			if params.BootAfterCreate {
				t.Error("provisioning started a VM without a boot image")
			}
			objects["vm"] = templateObject{ID: "vm", Type: "VM", Name: params.NameLabel, Description: params.NameDescription, Pool: "pool", PowerState: "Halted"}
			return "vm", nil
		case "vm.attachDisk":
			vbdID := "vbd-" + params.Position
			objects[vbdID] = templateObject{ID: vbdID, Type: "VBD", VM: "vm", VDI: params.VDI, Position: params.Position, Bootable: params.Bootable}
			vm.VBDs = append(slices.Clone(vm.VBDs), vbdID)
		case "vm.start":
			vm.PowerState = "Running"
		case "vm.stop":
			vm.PowerState = "Halted"
		case "vbd.delete":
			if params.ID != "vbd-0" {
				t.Errorf("deployment detached %q", params.ID)
			}
			delete(objects, params.ID)
			vm.VBDs = []string{"vbd-1"}
		default:
			t.Errorf("unexpected XO call %s", method)
			return nil, map[string]string{"message": "unexpected method"}
		}
		objects["vm"] = vm
		return nil, nil
	})
	upload := func(_ string, _ *os.File) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		nextDisk++
		incoming.ID = fmt.Sprintf("disk-%d", nextDisk)
		objects[incoming.ID] = incoming
		return incoming.ID, nil
	}
	if err := ensureImageVM(r, firstDigest, "disk-1", io.Discard, upload); err == nil {
		t.Fatal("created a VM without a published image")
	}
	if err := publishVMImage(r, firstImage, firstDigest, io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	var planned bytes.Buffer
	query := fmt.Sprintf(`{"sr":%q,"sha256":%q}`, sr, firstDigest)
	if err := readPublishedVHD(r, strings.NewReader(query), &planned); err != nil {
		t.Fatal(err)
	}
	var result map[string]string
	if err := json.Unmarshal(planned.Bytes(), &result); err != nil || result["boot_disk_id"] != "disk-1" {
		t.Fatalf("unexpected image selection %s: %v", planned.String(), err)
	}
	if err := ensureImageVM(r, firstDigest, result["boot_disk_id"], io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	if err := publishVMImage(r, firstImage, firstDigest, io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	if err := ensureImageVM(r, firstDigest, "disk-1", io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	if err := publishVMImage(r, secondImage, secondDigest, io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	if err := ensureImageVM(r, secondDigest, "disk-1", io.Discard, upload); err == nil {
		t.Fatal("accepted an image whose VDI differs from the plan")
	}
	if err := ensureImageVM(r, secondDigest, "disk-3", io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	if err := ensureImageVM(r, secondDigest, "disk-3", io.Discard, upload); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{
		"disk.import",
		"disk.import", "vm.create", "vm.attachDisk", "vm.attachDisk", "vm.start",
		"disk.import",
		"vm.stop", "vbd.delete", "vm.attachDisk", "vm.start",
	}
	if !slices.Equal(operations, want) {
		t.Fatalf("XO operations = %v; want %v", operations, want)
	}
	if objects["vbd-1"].VDI != "disk-2" || objects["vbd-0"].VDI != "disk-3" || objects["disk-1"].Type != "VDI" {
		t.Fatal("deployment did not preserve the state attachment and the previous boot VHD")
	}
}

// writeVMTestVHD creates a small distinct artifact for the disk upload fixture.
func writeVMTestVHD(t *testing.T, identity byte) (string, string) {
	t.Helper()
	data := make([]byte, 512)
	copy(data, "conectix")
	data[511] = identity
	path := filepath.Join(t.TempDir(), "disk.vhd")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	return path, hex.EncodeToString(digest[:])
}
