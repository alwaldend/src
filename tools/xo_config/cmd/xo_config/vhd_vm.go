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

// ensureImageVM provisions both disks, reconciles the selected boot VHD, and starts the VM.
func ensureImageVM(r *rpc, digest, plannedBootID string, out io.Writer, upload func(string, *os.File) (string, error)) error {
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
	boot, _, err := findPublishedBootVDI(objects, name, sr, digest)
	if err != nil {
		return fmt.Errorf("select boot image: %w", err)
	}
	if boot.ID == "" || boot.ID != plannedBootID {
		return errors.New("published boot VHD differs from the planned image")
	}
	if err := verifyVMVHDUse(objects, boot, vm.ID); err != nil {
		return fmt.Errorf("verify boot VHD attachment: %w", err)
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
	previous := attached[0]
	if previous.ID != "" && previous.VDI != boot.ID {
		vdi := objects[previous.VDI]
		priorDigest, marked := strings.CutPrefix(vdi.Description, vmBootMarker(name))
		decoded, err := hex.DecodeString(priorDigest)
		bootName := name + " boot"
		if vdi.Type != "VDI" || vdi.SR != sr || !marked || err != nil || len(decoded) != sha256.Size ||
			(vdi.Name != bootName && vdi.Name != bootName+" "+priorDigest) {
			return errors.New("boot replacement requires a recognized boot disk")
		}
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
	objects, err = waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		attached, err := vmDiskAttachments(objects, objects[vm.ID])
		return err == nil && attached[1].VDI == state.ID
	})
	if err != nil {
		return fmt.Errorf("verify persistent disk attachment: %w", err)
	}
	vm = objects[vm.ID]
	attached, err = vmDiskAttachments(objects, vm)
	if err != nil || attached[0].ID != previous.ID || attached[0].VDI != previous.VDI ||
		(vm.PowerState != "Halted" && vm.PowerState != "Running") {
		return errors.New("boot attachment changed during VM preparation")
	}
	if previous.ID != "" && previous.VDI != boot.ID {
		objects, err = detachBootDisk(r, vm, previous, attached[1])
		if err != nil {
			return err
		}
		vm = objects[vm.ID]
	}
	if previous.VDI != boot.ID {
		if err := attachVMVHD(r, vm, boot.ID, 0); err != nil {
			return err
		}
	}
	if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
		disks, err := vmDiskAttachments(objects, objects[vm.ID])
		return err == nil && disks[0].VDI == boot.ID && disks[1].ID == attached[1].ID && disks[1].VDI == state.ID
	}); err != nil {
		return fmt.Errorf("verify deployed image and persistent disk: %w", err)
	}
	if vm.PowerState == "Halted" {
		if err := r.call("vm.start", map[string]string{"id": vm.ID}, nil); err != nil {
			return fmt.Errorf("start VM %q: %w", name, err)
		}
		if _, err := waitTemplateInventory(r, func(objects map[string]templateObject) bool {
			return objects[vm.ID].PowerState == "Running"
		}); err != nil {
			return fmt.Errorf("verify running VM %q: %w", name, err)
		}
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"vm_id": vm.ID, "boot_disk_id": boot.ID, "state_disk_id": state.ID, "sha256": strings.ToLower(digest)}); err != nil {
		return fmt.Errorf("write image deployment result: %w", err)
	}
	return nil
}

// publishVMImage imports a checksum-identified boot VHD without changing a VM.
func publishVMImage(r *rpc, image, digest string, out io.Writer, upload func(string, *os.File) (string, error)) error {
	name, srName := os.Getenv("XO_VM_NAME"), os.Getenv("XO_VM_SR_NAME")
	if name == "" || srName == "" {
		return errors.New("XO_VM_NAME and XO_VM_SR_NAME are required")
	}
	file, err := checkedImage(localDiskPath(image), digest, "vhd")
	if err != nil {
		return fmt.Errorf("verify boot VHD: %w", err)
	}
	defer file.Close()
	objects, err := templateInventory(r)
	if err != nil {
		return fmt.Errorf("read image storage inventory: %w", err)
	}
	repository, err := findVMObject(objects, "SR", srName)
	if err != nil {
		return fmt.Errorf("select image storage: %w", err)
	}
	if repository.ID == "" || repository.Pool == "" {
		return fmt.Errorf("image storage repository %q is unavailable", srName)
	}
	boot, disk, err := findPublishedBootVDI(objects, name, repository.ID, digest)
	if err != nil {
		return fmt.Errorf("select published boot image: %w", err)
	}
	if boot.ID == "" {
		disk.file = file
		boot.ID, err = importVMVHD(r, upload, repository.ID, disk)
		if err != nil {
			return fmt.Errorf("publish boot VHD: %w", err)
		}
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"boot_disk_id": boot.ID, "sha256": strings.ToLower(digest)}); err != nil {
		return fmt.Errorf("write published image result: %w", err)
	}
	return nil
}

// readPublishedVHD resolves the requested boot VDI during Terraform planning.
func readPublishedVHD(r *rpc, in io.Reader, out io.Writer) error {
	var query map[string]string
	if err := json.NewDecoder(io.LimitReader(in, 1<<16)).Decode(&query); err != nil {
		return fmt.Errorf("read boot image query: %w", err)
	}
	objects, err := templateInventory(r)
	if err != nil {
		return fmt.Errorf("read published image inventory: %w", err)
	}
	boot, _, err := findPublishedBootVDI(objects, os.Getenv("XO_VM_NAME"), query["sr"], query["sha256"])
	if err != nil {
		return fmt.Errorf("select planned boot VHD: %w", err)
	}
	if boot.ID == "" {
		return errors.New("selected boot VHD is not published in the website storage repository")
	}
	if err := json.NewEncoder(out).Encode(map[string]string{"boot_disk_id": boot.ID}); err != nil {
		return fmt.Errorf("write planned image result: %w", err)
	}
	return nil
}

// findPublishedBootVDI selects a boot image by digest and verifies its storage and marker.
func findPublishedBootVDI(objects map[string]templateObject, name, sr, digest string) (templateObject, vmDiskInput, error) {
	var disk vmDiskInput
	decoded, err := hex.DecodeString(digest)
	if name == "" || objects[sr].Type != "SR" || err != nil || len(decoded) != sha256.Size {
		return templateObject{}, disk, errors.New("VM name, storage repository and boot SHA-256 are required")
	}
	digest = strings.ToLower(digest)
	bootName := name + " boot"
	disk = vmDiskInput{name: bootName + " " + digest, description: vmBootMarker(name) + digest}
	vdi, err := findVMObject(objects, "VDI", disk.name)
	if err != nil {
		return vdi, disk, fmt.Errorf("select boot VHD %q: %w", disk.name, err)
	}
	if vdi.ID == "" {
		legacy, err := findVMObject(objects, "VDI", bootName)
		if err != nil {
			return vdi, disk, fmt.Errorf("select legacy boot VHD: %w", err)
		}
		if legacy.ID != "" && legacy.SR == sr && legacy.Description == disk.description {
			return legacy, disk, nil
		}
	}
	if vdi.ID != "" && (vdi.SR != sr || vdi.Description != disk.description) {
		return vdi, disk, fmt.Errorf("boot VHD %q does not match its storage or ownership", disk.name)
	}
	return vdi, disk, nil
}

// vmBootMarker identifies boot images belonging to the configured website VM.
func vmBootMarker(name string) string {
	return vmOwnership(name) + "; boot sha256="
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
	if err := verifyVMVHDUse(objects, vdi, vmID); err != nil {
		return vdi, err
	}
	return vdi, nil
}

// verifyVMVHDUse rejects a VHD that is attached to any other VM.
func verifyVMVHDUse(objects map[string]templateObject, vdi templateObject, vmID string) error {
	for _, object := range objects {
		if object.Type == "VBD" && object.VDI == vdi.ID && object.VM != vmID {
			return fmt.Errorf("disk %q is already attached to another VM", vdi.Name)
		}
	}
	return nil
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
