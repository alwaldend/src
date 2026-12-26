---
title: Tf modules
description: Reusable Terraform modules for Vault, virtual machines, storage, and Vast.ai
statuses:
  - active
tags:
  - terraform
---

This project contains reusable Terraform modules for Vault configuration,
Proxmox and [XCP-ng virtual machines](xenorchestra_vm/README.md), backup
storage, and related infrastructure. The
module collection is still in progress. The [Vast.ai team module](vastai_team/README.md)
composes managed or existing teams and project API keys while callers select
provider credentials and own secret storage.
The [Vast.ai offer module](vastai_offer/README.md) selects a verified GPU for
direct and shared rentals. The [Vast.ai application instance module](vastai_instance/README.md) owns
constrained rentals and SSH-only or password-protected HTTPS access with at least
32 GiB VRAM. [Forge](vastai_instance_imagegen_forge/README.md) and
[ComfyUI](vastai_instance_imagegen_comfyui/README.md) modules supply native runtime
configuration and model paths. Creating a consumer does not authorize a paid rental.

The [TrueNAS dataset module](truenas_dataset/README.md) creates a protected child
from `parent` and inline `config`, with shared defaults, private account ownership
and optional standard SMB exports.

The [Talos cluster module](talos_cluster_xcpng/README.md) provisions XCP-ng
guests through Xen Orchestra and bootstraps Kubernetes with Talos.
The [MetalLB module](helm_metallb/README.md) installs a layer 2 address
pool. The [Traefik module](helm_traefik/README.md) requests a dedicated
address from that pool for HTTPS ingress.

## Links

- Source code: https://github.com/alwaldend/src/tree/master/projects/tf_modules
- Docs: https://developer.hashicorp.com/terraform/language/modules

## Features

- Terraform modules
