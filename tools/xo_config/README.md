---
title: Xen Orchestra configuration CLI
description: Xen Orchestra configuration, template import, and inventory commands
---

`//tools/xo_config` provides the Xen Orchestra CLI used by the repository's
infrastructure workflows. See the [XCP-ng runbook](../../infra/xcp_ng/README.md)
for targets that supply authentication and deployment inputs.

Run `bazel run //tools/xo_config -- --help` to list commands, or pass
`<command> --help` for command-specific usage. `import-template` takes an
optional image path and otherwise reads `XO_TEMPLATE_IMAGE`. Its `--vhd` flag
sets the default format when `XO_TEMPLATE_FORMAT` is unset.

`convert-vhd RAW OUTPUT.vhd` converts a local raw disk to dynamic VHD and
verifies its guest-visible data with host `qemu-img`. It publishes the verified
VHD at a new path and prints its SHA-256. This command runs locally without XO
credentials.

`publish-vhd IMAGE SHA256` verifies a boot VHD and imports it into the
repository named by `XO_VM_SR_NAME`. `XO_VM_NAME` scopes the image label and
ownership marker. Repeat publication reuses the VDI for the same digest.

`find-boot-vhd` accepts a Terraform external data query with `sr` and `sha256`
and returns the verified `boot_disk_id` from XO inventory.

`ensure-image-vm` reconciles the VM selected by `XO_VM_NAME` through Terraform.
Supply `XO_VM_TEMPLATE`, `XO_VM_NETWORK`, `XO_VM_SR`, `XO_VM_RESOURCE_SET`,
and the planned image in `XO_VM_BOOT_VDI` and `XO_VM_BOOT_SHA256`. It verifies
the selected image before provisioning, attaches the boot VHD at position 0
and the persistent disk at position 1, then starts the VM. Boot replacements
retain the earlier boot VDI. Unrecognized attachments stop the operation.
Set `XO_VM_BOOT_FORCE_SHUTDOWN=true` only for guests whose XO integration
requires a hard shutdown to switch boot disks.

Provide a prebuilt state VHD and digest through `XO_VM_STATE_IMAGE` and
`XO_VM_STATE_SHA256`, or specify `XO_VM_STATE_LABEL`,
`XO_VM_STATE_MARKER_FILE`, `XO_VM_STATE_MARKER`, and `XO_VM_STATE_TMPDIR` to
build a TFS seed at apply time. `XO_VM_EAB_PATH` optionally inserts a one-time
Vault ACME binding using the caller's scoped Vault session. Seed products
are staged privately and removed after upload. Publication and apply use the same
`XO_VM_LOCK_PATH` in the caller's `secrets` KV v2 namespace to serialize VM
operations across provisioning and deployment.
