---
title: Website on XCP-ng
description: Scoped Nanos website VM provisioning with persistent ACME state
---

This Terraform root provisions the local HTTPS website VM `alwaldend.com`.
It also serves an HTTPS redirect from `www.alwaldend.com` to the apex.
It authenticates using the website AppRole and uses its dedicated storage
repository and resource set. `:tf.plan` and `:tf.apply` manage the VM and its
persistent disk at position 1. A new VM stays halted until an image deploys.
On an existing installation, the first plan under this configuration replaces
the `terraform_data.website` record to drop its old image checksum. The
provisioner verifies the existing VM and persistent disk during that apply.
When creating the state disk, apply obtains a Vault ACME binding, builds a
labeled TFS disk under a private temporary directory, and removes staging files
after upload. The guest consumes the binding and keeps its ACME cache on that disk.

## Release and deploy a boot image

Give the Go image builder a path for a new artifact. It calls OPS with the
checked-in DC1 network settings and Vault trust root. OPS fetches the configured
Nanos release if needed. The builder then calls `xo_config convert-vhd`, which
uses host `qemu-img` to convert and verify the image and prints its SHA-256.

```sh
bazel run --config=release //projects/alwaldend.com:build_xcp_ng_image -- out/website.vhd
bazel run //projects/alwaldend.com:deploy_xcp_ng_image -- out/website.vhd SHA256
```

Use the digest reported by the build or the digest published with an existing
release. Deployment authenticates as the website AppRole and uploads the
verified boot VHD to Xen Orchestra. It checks the persistent disk, attaches
the boot disk at position 0, and starts the VM. Provisioning and deployment
share a per-VM lock in the website Vault namespace. If a process is killed,
check that the operation has ended and inspect XO before clearing its lock.

Deployment reuses a matching boot VHD and starts a halted VM. A different
image restarts the VM with the persistent disk attached. Earlier boot VDIs
can be selected for rollback by deploying their original artifact and digest.
XO requires a hard shutdown for boot replacement on this Nanos guest.
Detach the state VDI before deleting a VM outside Terraform so the next
VM can reattach the same disk.

The guest's Vault ACME client uses TLS-ALPN-01. The Vault resolver must
resolve the DC1 apex and `www` alias to the guest and reach it on TCP 443.
Deploy the dedicated Vault PKI role and guest before switching DC1 DNS.
The guest clock synchronizes over UDP 123. After a
boot with a stale hypervisor clock, initial ACME issuance can take a minute.
