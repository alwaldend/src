package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// vmDiskInput provides the image and ownership identity for one VM disk.
type vmDiskInput struct {
	// name is the inventory label.
	name string
	// description distinguishes provisioned images from unrelated VDIs.
	description string
	// file is the verified VHD used when the disk is absent.
	file *os.File
}

// ensureStateVM prepares a halted VM and attaches its persistent disk without
// selecting or starting a boot image. It also verifies already running VMs.
func ensureStateVM(r *rpc, out io.Writer, upload func(string, *os.File) (string, error)) error {
	name, sr := os.Getenv("XO_VM_NAME"), os.Getenv("XO_VM_SR")
	template, network, resourceSet := os.Getenv("XO_VM_TEMPLATE"), os.Getenv("XO_VM_NETWORK"), os.Getenv("XO_VM_RESOURCE_SET")
	if name == "" || sr == "" || template == "" || network == "" || resourceSet == "" {
		return errors.New("VM name, storage repository, template, network and resource set are required")
	}
	objects, vm, err := managedVMInventory(r, name)
	if err != nil {
		return err
	}
	base, repository, vifNetwork := objects[template], objects[sr], objects[network]
	if base.Type != "VM-template" || repository.Type != "SR" || vifNetwork.Type != "network" ||
		repository.Pool == "" || base.Pool != repository.Pool || vifNetwork.Pool != repository.Pool ||
		(vm.ID != "" && vm.Pool != repository.Pool) {
		return errors.New("the VM, template, network and storage repository must belong to the same pool")
	}

	disk := vmStateDisk(name)
	state, err := findVMVHD(objects, disk, sr, vm.ID)
	if err != nil {
		return err
	}
	attached, err := vmDiskAttachments(objects, vm)
	if err != nil || (attached[1].ID != "" && attached[1].VDI != state.ID) ||
		(vm.PowerState == "Running" && (attached[0].ID == "" || attached[1].ID == "")) {
		return errors.New("existing VM has an unexpected disk layout")
	}
	if state.ID == "" {
		if vm.ID != "" {
			return errors.New("existing VM has lost its persistent disk")
		}
		seed, cleanup, err := openStateVHD()
		if err != nil {
			return fmt.Errorf("prepare new state disk: %w", err)
		}
		defer cleanup()
		disk.file = seed
		state.ID, err = importVMVHD(r, upload, sr, disk)
		if err != nil {
			return err
		}
	}
	if vm.ID == "" {
		var vmID string
		if err := r.call("vm.create", map[string]any{
			"template": template, "resourceSet": resourceSet, "name_label": name, "name_description": vmOwnership(name),
			"CPUs": 2, "memory": int64(1 << 30), "VDIs": []any{}, "VIFs": []map[string]string{{"network": network}},
			"bootAfterCreate": false,
		}, &vmID); err != nil {
			return fmt.Errorf("create VM %q: %w", name, err)
		}
		objects, err = waitTemplateInventory(r, func(objects map[string]templateObject) bool {
			vm := objects[vmID]
			return vm.Type == "VM" && vm.Description == vmOwnership(name) && vm.PowerState == "Halted"
		})
		if err != nil {
			return fmt.Errorf("wait for newly created VM %q: %w", name, err)
		}
		vm = objects[vmID]
		attached, err = vmDiskAttachments(objects, vm)
		if err != nil || attached[0].ID != "" || attached[1].ID != "" {
			return errors.New("new VM is not diskless")
		}
	}
	if attached[1].ID == "" {
		if err := attachVMVHD(r, vm, state.ID, 1); err != nil {
			return err
		}
	}
	if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		attached, err := vmDiskAttachments(objects, objects[vm.ID])
		return err == nil && attached[1].VDI == state.ID
	}); err != nil {
		return fmt.Errorf("verify persistent disk attachment: %w", err)
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"vm_id": vm.ID, "state_disk_id": state.ID}); err != nil {
		return fmt.Errorf("write provisioned VM result: %w", err)
	}
	return nil
}

// deployVMImage installs a verified boot VHD on an already provisioned VM.
func deployVMImage(r *rpc, image, digest string, out io.Writer, upload func(string, *os.File) (string, error)) error {
	name := os.Getenv("XO_VM_NAME")
	if name == "" {
		return errors.New("XO_VM_NAME is required")
	}
	image = localDiskPath(image)
	boot, err := checkedImage(image, digest, "vhd")
	if err != nil {
		return fmt.Errorf("verify boot VHD: %w", err)
	}
	defer boot.Close()
	digest = strings.ToLower(digest)

	objects, vm, err := managedVMInventory(r, name)
	if err != nil {
		return err
	}
	if vm.ID == "" {
		return fmt.Errorf("provision VM %q and its persistent disk before deploying an image", name)
	}
	attached, err := vmDiskAttachments(objects, vm)
	if err != nil || attached[1].ID == "" || (vm.PowerState == "Running" && attached[0].ID == "") {
		return errors.New("VM has an unexpected disk layout")
	}
	sr := objects[attached[1].VDI].SR
	repository := objects[sr]
	state, err := findVMVHD(objects, vmStateDisk(name), sr, vm.ID)
	if err != nil {
		return err
	}
	if repository.Type != "SR" || repository.Pool != vm.Pool || vm.Pool == "" || state.ID != attached[1].VDI {
		return errors.New("VM has no verified persistent disk")
	}

	bootName, bootMarker := name+" boot", vmOwnership(name)+"; boot sha256="
	disk := vmDiskInput{name: bootName + " " + digest, description: bootMarker + digest, file: boot}
	// Reuse a matching image from before boot disks were named by digest.
	legacy, err := findVMObject(objects, "VDI", bootName)
	if err != nil {
		return fmt.Errorf("select legacy boot disk: %w", err)
	}
	if legacy.ID != "" && legacy.SR == sr && legacy.Description == disk.description {
		disk.name = bootName
	}
	desired, err := findVMVHD(objects, disk, sr, vm.ID)
	if err != nil {
		return err
	}
	previous := attached[0]
	if previous.ID != "" && previous.VDI != desired.ID {
		vdi := objects[previous.VDI]
		priorDigest, marked := strings.CutPrefix(vdi.Description, bootMarker)
		decoded, err := hex.DecodeString(priorDigest)
		if vdi.Type != "VDI" || vdi.SR != sr || !marked || err != nil || len(decoded) != sha256.Size ||
			(vdi.Name != bootName && vdi.Name != bootName+" "+priorDigest) {
			return errors.New("boot replacement requires a recognized boot disk")
		}
	}
	if desired.ID == "" {
		desired.ID, err = importVMVHD(r, upload, sr, disk)
		if err != nil {
			return err
		}
	}
	if previous.ID != "" && previous.VDI != desired.ID {
		objects, err = detachBootDisk(r, vm, previous, attached[1])
		if err != nil {
			return err
		}
		vm = objects[vm.ID]
	}
	if previous.VDI != desired.ID {
		if err := attachVMVHD(r, vm, desired.ID, 0); err != nil {
			return err
		}
	}
	if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		disks, err := vmDiskAttachments(objects, objects[vm.ID])
		return err == nil && disks[0].VDI == desired.ID && disks[1].ID == attached[1].ID && disks[1].VDI == state.ID
	}); err != nil {
		return fmt.Errorf("verify deployed image and persistent disk: %w", err)
	}
	if vm.PowerState == "Halted" {
		if err := r.call("vm.start", map[string]string{"id": vm.ID}, nil); err != nil {
			return fmt.Errorf("start VM %q: %w", name, err)
		}
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"vm_id": vm.ID, "boot_disk_id": desired.ID, "state_disk_id": state.ID, "sha256": digest}); err != nil {
		return fmt.Errorf("write image deployment result: %w", err)
	}
	return nil
}

// vmOwnership identifies a VM created by the two-disk provisioning workflow.
func vmOwnership(name string) string {
	return "Managed two-disk VM: " + name
}

// vmStateDisk identifies the separately retained state VHD.
func vmStateDisk(name string) vmDiskInput {
	return vmDiskInput{name: name + " state", description: vmOwnership(name) + "; persistent state"}
}

// managedVMInventory reads XO inventory and verifies any matching managed VM.
func managedVMInventory(r *rpc, name string) (map[string]templateObject, templateObject, error) {
	objects, err := templateInventory(r)
	if err != nil {
		return nil, templateObject{}, fmt.Errorf("read VM inventory: %w", err)
	}
	vm, err := findVMObject(objects, "VM", name)
	if err != nil {
		return nil, templateObject{}, fmt.Errorf("select VM: %w", err)
	}
	if vm.ID != "" && (vm.Description != vmOwnership(name) || (vm.PowerState != "Halted" && vm.PowerState != "Running")) {
		return nil, templateObject{}, errors.New("existing VM does not match the managed name and power state")
	}
	return objects, vm, nil
}

// findVMVHD verifies storage and ownership of an existing disk and its attachments.
func findVMVHD(objects map[string]templateObject, disk vmDiskInput, sr, vmID string) (templateObject, error) {
	vdi, err := findVMObject(objects, "VDI", disk.name)
	if err != nil {
		return vdi, fmt.Errorf("select disk %q: %w", disk.name, err)
	}
	if vdi.ID == "" {
		return vdi, nil
	}
	if vdi.SR != sr || vdi.Description != disk.description {
		return vdi, fmt.Errorf("existing disk %q does not match its storage or ownership", disk.name)
	}
	for _, object := range objects {
		if object.Type == "VBD" && object.VDI == vdi.ID && object.VM != vmID {
			return vdi, fmt.Errorf("disk %q is already attached to another VM", disk.name)
		}
	}
	return vdi, nil
}

// importVMVHD uploads and verifies a disk in the intended storage repository.
func importVMVHD(r *rpc, upload func(string, *os.File) (string, error), sr string, disk vmDiskInput) (string, error) {
	var capability map[string]string
	if err := r.call("disk.import", map[string]string{
		"sr": sr, "type": "vhd", "name": disk.name, "description": disk.description,
	}, &capability); err != nil {
		return "", fmt.Errorf("allocate upload for disk %q: %w", disk.name, err)
	}
	id, err := upload(capability["$sendTo"], disk.file)
	if err != nil {
		return "", fmt.Errorf("upload disk %q: %w", disk.name, err)
	}
	if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		vdi := objects[id]
		return vdi.Type == "VDI" && vdi.SR == sr && vdi.Name == disk.name && vdi.Description == disk.description
	}); err != nil {
		return "", fmt.Errorf("verify imported disk %q: %w", disk.name, err)
	}
	return id, nil
}

// attachVMVHD places a disk at its assigned position on a stopped VM.
func attachVMVHD(r *rpc, vm templateObject, diskID string, position int) error {
	if vm.PowerState != "Halted" {
		return errors.New("halt the managed VM before attaching a missing disk")
	}
	if err := r.call("vm.attachDisk", map[string]any{
		"vm": vm.ID, "vdi": diskID, "position": strconv.Itoa(position), "mode": "RW", "bootable": position == 0,
	}, nil); err != nil {
		return fmt.Errorf("attach disk %q at position %d: %w", diskID, position, err)
	}
	return nil
}

// findVMObject resolves one visible object of the given kind and label.
func findVMObject(objects map[string]templateObject, kind, name string) (templateObject, error) {
	var found templateObject
	for _, object := range objects {
		if object.Type == kind && object.Name == name {
			if found.ID != "" || object.ID == "" {
				return templateObject{}, fmt.Errorf("ambiguous %s named %q", kind, name)
			}
			found = object
		}
	}
	return found, nil
}

// detachBootDisk halts the VM and removes only the old boot attachment.
func detachBootDisk(r *rpc, vm, boot, state templateObject) (map[string]templateObject, error) {
	if vm.PowerState == "Running" {
		force := os.Getenv("XO_VM_BOOT_FORCE_SHUTDOWN") == "true"
		if err := r.call("vm.stop", map[string]any{"id": vm.ID, "force": force}, nil); err != nil {
			return nil, fmt.Errorf("shut down managed VM for boot replacement: %w", err)
		}
	}
	if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		current := objects[vm.ID]
		attached, err := vmDiskAttachments(objects, current)
		return err == nil && current.PowerState == "Halted" && attached[0].ID == boot.ID && attached[0].VDI == boot.VDI &&
			attached[1].ID == state.ID && attached[1].VDI == state.VDI
	}); err != nil {
		return nil, fmt.Errorf("verify halted VM before boot replacement: %w", err)
	}
	if err := r.call("vbd.delete", map[string]string{"id": boot.ID}, nil); err != nil {
		return nil, fmt.Errorf("detach previous boot disk: %w", err)
	}
	objects, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		current := objects[vm.ID]
		attached, err := vmDiskAttachments(objects, current)
		return err == nil && current.PowerState == "Halted" && attached[0].ID == "" && objects[boot.VDI].Type == "VDI" &&
			attached[1].ID == state.ID && attached[1].VDI == state.VDI
	})
	if err != nil {
		return nil, fmt.Errorf("verify detached boot disk and preserved state disk: %w", err)
	}
	return objects, nil
}

// vmDiskAttachments verifies and returns the boot and state disk attachments.
func vmDiskAttachments(objects map[string]templateObject, vm templateObject) ([2]templateObject, error) {
	var attached [2]templateObject
	for _, id := range vm.VBDs {
		vbd := objects[id]
		position, err := strconv.Atoi(fmt.Sprint(vbd.Position))
		if vbd.Type != "VBD" || vbd.ID != id || vbd.VM != vm.ID || err != nil {
			return attached, errors.New("VM has an unrecognized disk attachment")
		}
		if vbd.CD && vbd.VDI == "" && position >= len(attached) {
			continue
		}
		if position < 0 || position >= len(attached) || vbd.CD || vbd.VDI == "" ||
			vbd.Bootable != (position == 0) || attached[position].ID != "" {
			return attached, errors.New("VM has an unexpected disk or boot position")
		}
		attached[position] = vbd
	}
	return attached, nil
}
