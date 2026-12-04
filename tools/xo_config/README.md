---
title: Xen Orchestra configuration CLI
description: Xen Orchestra configuration, template import, and inventory commands
---

`//tools/xo_config` provides the Xen Orchestra CLI used by the repository's
infrastructure workflows. See the [XCP-ng runbook](../../infra/xcp_ng/README.md)
for targets that supply authentication and deployment inputs.

`convert-vhd RAW OUTPUT.vhd` converts a local raw disk to dynamic VHD and
verifies its guest-visible data with host `qemu-img`. It publishes the verified
VHD at a new path and prints its SHA-256. This command runs locally without XO
credentials.

`ensure-state-vm` creates a new VM halted and attaches its persistent state
VHD at position 1. Supply `XO_VM_NAME`, `XO_VM_TEMPLATE`, `XO_VM_NETWORK`,
`XO_VM_SR`, and `XO_VM_RESOURCE_SET`. It verifies existing VMs and their state disk.

`deploy-vhd IMAGE SHA256` installs a boot VHD on the managed VM identified by
`XO_VM_NAME`. It imports the verified image into the persistent disk's SR,
attaches it at position 0, verifies both attachments, and starts the VM. For
replacements, it imports the new image before shutting down the VM and retains
the previous boot VHD for rollback. Unrecognized attachments stop the operation.
Set `XO_VM_BOOT_FORCE_SHUTDOWN=true` only for guests whose XO integration
requires a hard shutdown to switch boot disks.

Provide a prebuilt state VHD and digest through `XO_VM_STATE_IMAGE` and
`XO_VM_STATE_SHA256`, or specify `XO_VM_STATE_LABEL`,
`XO_VM_STATE_MARKER_FILE`, `XO_VM_STATE_MARKER`, and `XO_VM_STATE_TMPDIR` to
build a TFS seed at apply time. `XO_VM_EAB_PATH` optionally inserts a one-time
Vault ACME binding using the caller's scoped Vault session. Seed products
are staged privately and removed after upload. Both commands use the same
`XO_VM_LOCK_PATH` in the caller's `secrets` KV v2 namespace to serialize VM
operations across provisioning and deployment.
