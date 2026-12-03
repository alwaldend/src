---
title: flux
date: 2026-06-29
description: Flux cluster bootstrap and workload deployment
tags:
  - flux
  - dns
  - vault
---

The [Talos control plane and worker](tf_setup/README.md) run on XCP-ng. During Kubernetes
bootstrap, Talos installs the cluster administrator binding for the Flux
deployment AppRole's Vault group. The [workload root](tf/README.md)
then installs Flux through the private Kubernetes API.

- [DNS](dns/README.md) manages the Flux host and Operator ingress records.
- [AppRole](approle/README.md) manages the Vault identity used for DNS, Xen
  Orchestra login, workload authentication, and Terraform state.

## Previous K3s deployment

[![K3s network showing browser access, Vault sign-in and certificate renewal, and Terraform and Forgejo deployment paths](docs/assets/network.svg)](docs/assets/network.svg)

The three Vault nodes show the same service from different network paths.
[Vertical network diagram](docs/assets/network-vertical.svg) ·
[Interactive 3D network diagram](docs/assets/network.3d.html)

Views with one Vault node are available in
[horizontal](docs/assets/network-single-vault.svg),
[vertical](docs/assets/network-single-vault-vertical.svg), and
[interactive 3D](docs/assets/network-single-vault.3d.html) layouts.
