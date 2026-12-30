---
title: Flux cluster
description: Single-node Talos cluster, Flux bootstrap and Git sync
tags:
  - flux
  - dns
  - vault
---

This project provisions a single schedulable Talos control plane on XCP-ng
and bootstraps Flux from [one local Kustomization](bootstrap/kustomization.yaml). Cluster setup
and Flux bootstrap have independent lifecycles.

## Provisioning

Each Terraform root has separate state.

1. [AppRole](approle/README.md) manages Vault identities, policies, PKI and OIDC.
2. [DNS](dns/README.md) manages the API and node names and reserves ingress addresses.
3. [Cluster setup](tf_setup/README.md) provisions the VM and Kubernetes API,
   configures administrator access and publishes issuer metadata in Vault.
4. [Flux bootstrap](tf/README.md) installs the operator and the public server
   CA, then applies the FluxInstance to start Git sync.

## Operator network access

The DNS aliases for `operator.flux.alwaldend.com` and the
[public gateway route](../ingress/README.md) remain reserved. The operator
Service is cluster-internal. Bootstrap creates no ingress. The private
Kubernetes API remains at `https://flux.alwaldend.com:6443`.

## Git sync

The [FluxInstance](bootstrap/instance.yaml)
asks the operator to create the `flux-system` GitRepository and Kustomization
in `flux-system`. They follow `master` on Forgejo and reconcile
[infra/flux/sync](sync/kustomization.yaml). The initial resource list is empty.

Changes to that directory can deploy to the Flux cluster. Keep it under
platform control. Register remote workloads there using a Flux Kustomization
with an explicit target cluster and a path to the workload overlay under
`infra/<project>/kustomization/`. Never include a remote workload's manifests
directly in the hub's resource list.

The [target list](deployment-targets.json) still controls API access from
registered nodes. The [Harbor cluster](../harbor/tf_setup/README.md#flux-access)
still trusts the `harbor/harbor-deployer` identity. Only platform administrators
should be able to recreate that namespace and ServiceAccount. Remote deployments
also require [issuer discovery](tf_setup/README.md#service-account-discovery).

## Historical diagrams

These diagrams show the former installation and deployment proposal.

- [Cluster architecture](docs/architecture.mmd)
- [Operator network access](docs/network-access.mmd)
- [Proposed project deployments](docs/project-deployments.mmd)
