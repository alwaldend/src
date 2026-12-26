---
title: Nas
date: 2026-08-23
description: TrueNAS storage, management networking and Nextcloud
tags:
  - nas
  - truenas
---

The [DNS Terraform package](dns/README.md) manages this owner's DNS records through
its dedicated Vault AppRole. The separate [TrueNAS root](truenas/README.md)
manages the pool, datasets, network settings and
[Nextcloud HTTPS](truenas/README.md#nextcloud-https) in its own state. Existing NAS resources are
adopted through that root; appliance installation remains outside these roots.
The [TrueNAS root](truenas/README.md) creates the AppRole namespaces, with
the [development namespace](approles/src_infra_dev/README.md) in its existing
state. The [VM disk storage root](xcp_ng_vm_storage/README.md) creates the
`vm_disks` child dataset and XCP-ng export in each namespace.

## Architecture

This diagram describes the maintained architecture source, not live inventory or service health.
The [Mermaid source](docs/architecture.mmd) is authoritative; Bazel renders its light and dark SVGs.

[![Truenas architecture](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Links

- Docs: https://www.truenas.com/
