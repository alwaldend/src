---
title: Flux Operator bootstrap
description: Install the operator on the existing Talos cluster
---

This root owns the [operator overlay](../../../projects/kustomization/flux-operator/kustomization.yaml).
It installs the upstream `cluster-admin` binding for the operator ServiceAccount.
The Service is internal to the cluster. Git sync, a `FluxInstance`, ingress
and remote deployment accounts are outside this root.

## Prerequisites

Complete [cluster setup](../tf_setup/README.md) and check that the node is
Ready and schedulable. The node must be able to pull the
[pinned operator image](../../images/defs/flux_operator/images.json) from Forgejo.

The `workloads` configuration uses the existing Flux AppRole and the workload
state backend in Vault. AL reads the Kubernetes CA from the Talos record and
requests a short-lived OIDC ID token for the cluster. Terraform passes the
token to the provider as a sensitive, ephemeral input. The API endpoint
comes from [Flux DNS](../dns/dnsconfig.json).

## Verify offline

```sh
bazel test //infra/flux/tf:all //infra/images/defs/flux_operator:inventory_test
```

Bazel stages the overlay and its vendored base together with their relative
paths intact. The test runs the real Kustomize renderer and overrides the
Kubernetes resources. It needs no Vault login, backend or cluster connection.

## Deploy

From dev1, review the plan and the interactive apply with the workload root.

```sh
bazel run //infra/flux/tf:tf.plan
bazel run //infra/flux/tf:tf.apply
```

On an empty cluster, expect 13 resources. Terraform creates the `flux-system`
namespace and four CRDs before the remaining eight objects, then waits for
the `flux-operator` Deployment. Verify that the Deployment is available.
Before removing this root, inspect dependent resources. Deleting the
namespace or CRDs also deletes their contents.
