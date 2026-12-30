---
title: Flux cluster
description: Single-node Talos cluster, Flux Operator bootstrap, DNS and Vault identities
tags:
  - flux
  - dns
  - vault
---

This project provisions a single schedulable Talos control plane on XCP-ng
and installs Flux Operator from a local Kustomize overlay. Cluster setup
and operator bootstrap have independent lifecycles.

## Provisioning

Each Terraform root has separate state.

1. [AppRole](approle/README.md) manages Vault identities, policies, PKI and OIDC.
2. [DNS](dns/README.md) manages the API and node names and reserves ingress addresses.
3. [Cluster setup](tf_setup/README.md) provisions the VM and Kubernetes API,
   configures administrator access and publishes issuer metadata in Vault.
4. [Operator bootstrap](tf/README.md) installs the namespace, CRDs, RBAC,
   Service and Deployment.

## Operator network access

The DNS aliases for `operator.flux.alwaldend.com` and the
[public gateway route](../ingress/README.md) remain reserved. The operator
Service is cluster-internal. Bootstrap creates no ingress. The private
Kubernetes API remains at `https://flux.alwaldend.com:6443`.

## Git sync

Bootstrap creates no `FluxInstance` or Git source. The path
`infra/flux/sync/` is reserved for a future platform sync root.
Keep first-party overlays in [projects/kustomization](../../projects/kustomization/README.md).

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
