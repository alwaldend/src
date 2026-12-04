---
title: AppRole VM disk storage
description: Dedicated encrypted NAS exports for AppRole virtual disks
---

This NAS Terraform root creates `default/encrypted/approles/<approle>/vm_disks`
for every member of Vault's `approles` group. The corresponding SMB export
is named `<approle>_vm_disks`. Datasets
inherit encryption and have a default 64 GiB quota each. The quota caps
use without reserving that capacity. Only the XCP-ng NAS identity may
write to the exports, and only the configured XCP-ng hosts can connect.
AppRoles manage their virtual disks through Xen Orchestra.

Apply the [shared NAS root](../truenas/README.md) and unlock the encrypted
parent first. The [development NAS project](../approles/src_infra_dev/README.md)
provides its existing namespace. This stage verifies that each namespace
exists and is encrypted and unlocked. Review and apply it using
`//infra/nas/xcp_ng_vm_storage:tf`, then follow the
[XCP-ng storage rollout](../../xcp_ng/README.md#approle-vm-disk-storage).
The dataset module protects VM storage from deletion. AppRole offboarding
requires an explicit retention decision before changing storage state.
