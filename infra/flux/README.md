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

## Architecture

The Kubernetes API server, scheduler, controller manager, and etcd run on
`controlplane1`. The kubelet on `worker1` registers with the API server and
runs the Flux pods assigned to it.

Helm installs the Flux Operator and creates the `flux` FluxInstance through
the private Kubernetes API. The Operator watches that resource and reconciles
the Flux controller deployments. Each arrow starts at the component taking
the named action.

[![Kubernetes node placement and Flux deployment, reconciliation, and LAN access](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## In-place Talos upgrades

The [upgrade command](tf_setup/README.md#upgrade-talos-in-place) checks
both nodes before changing either. With `--apply`, each outdated node
pulls the same Xen-enabled installer from Forgejo by digest. The VMs
and their disks stay in place.

[![Local installer publication, Talos preflight checks and sequential upgrades of controlplane1 and worker1](docs/assets/talos-upgrade.svg)](docs/assets/talos-upgrade.svg)

The command skips nodes already at the target version and stops on any
failed check. Schedule downtime and verify an etcd snapshot before applying.
