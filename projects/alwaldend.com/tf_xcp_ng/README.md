---
title: Website on XCP-ng
description: Scoped Nanos website VM provisioning with persistent ACME state
---

This Terraform root provisions the local HTTPS website VM `alwaldend.com`.
It also serves an HTTPS redirect from `www.alwaldend.com` to the apex.
It authenticates using the website AppRole and uses its dedicated storage
repository and resource set. `:tf.plan` resolves the published boot VHD
selected by `boot_image_sha256`. `:tf.apply` provisions the VM, attaches the
verified boot VHD at position 0 and the persistent TFS disk at position 1, then
starts the guest. When creating the state disk, apply obtains a Vault ACME
binding, builds a labeled TFS disk in a private temporary directory, and
removes the staging files after upload. The guest consumes the binding and
keeps its ACME cache on that disk.

## Unikernel deployment diagram

[![Bazel publishes a verified Nanos boot VHD. Terraform selects the VHD and configures the DC1 VM and its persistent ACME disk.](assets/unikernel-deployment.svg)](assets/unikernel-deployment.svg)

[Mermaid source](unikernel-deployment.mmd)

## Publish and select a boot image

Give the Go image builder a path for a new artifact. It calls OPS with the
checked-in DC1 network settings and Vault trust root. OPS fetches the configured
Nanos release if needed. The builder then calls `xo_config convert-vhd`, which
uses host `qemu-img` to convert and verify the image and prints its SHA-256.

```sh
bazel run --config=release //projects/alwaldend.com:build_xcp_ng_image -- out/website.vhd
bazel run //projects/alwaldend.com:publish_xcp_ng_image -- out/website.vhd SHA256
```

Pass the digest reported by the build. Publication authenticates as the
website AppRole, verifies the file, and imports it into the site's Xen
Orchestra storage repository under its digest. Publishing the same image
again reuses the existing VDI.

Select a published release by updating `boot_image_sha256` in Terraform.
Review the full plan and apply it through the owning `:tf.apply` target.
The apply reuses the VM and its persistent disk. A changed image replaces
the boot attachment and restarts the existing VM. Selecting an earlier digest
rolls back to its retained boot VDI. XO requires a hard shutdown for boot
replacement on this Nanos guest.

Publication and apply share a per-VM lock in the website Vault namespace.
If a process is killed, check that it has ended and inspect XO before clearing
its lock. The initial pin selects the boot VHD already attached to the live
VM. If the Terraform state predates image pinning, Terraform replaces
`module.website.terraform_data.image_vm` to record the digest and VDI ID.
Applying that record verifies the existing attachments and keeps the guest
running.

Detach the state VDI before deleting a VM outside Terraform so the next
VM can reattach the same disk.

The guest's Vault ACME client uses TLS-ALPN-01. The Vault resolver must
resolve the DC1 apex and `www` alias to the guest and reach it on TCP 443.
Deploy the dedicated Vault PKI role and guest before switching DC1 DNS.
The guest clock synchronizes over UDP 123. After a
boot with a stale hypervisor clock, initial ACME issuance can take a minute.
