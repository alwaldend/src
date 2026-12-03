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
