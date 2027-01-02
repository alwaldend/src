---
title: Flux bootstrap
description: Install the operator and start Git sync on the existing Talos cluster
---

Terraform renders [one bootstrap Kustomization](../bootstrap/kustomization.yaml)
and applies it in three stages.

1. Create the `flux-system` namespace and four operator CRDs.
2. Install the [operator](../../../projects/kustomization/flux-operator/kustomization.yaml)
   with its upstream `cluster-admin` binding, internal Service and the
   [public server CA ConfigMap](../../../projects/kustomization/README.md#server-ca).
   Apply the [issuer discovery binding](../bootstrap/issuer-discovery.yaml)
   so target clusters can fetch the public signing keys.
3. Once the operator Deployment is ready and the CA exists, apply the
   [FluxInstance](../bootstrap/instance.yaml) to start anonymous Git sync over HTTPS.

The operator manages the source and Kustomize controllers, the GitRepository
and the root Flux Kustomization. Ingress and remote deployment identities
remain separate.

Terraform owns the [bootstrap namespace](../bootstrap/namespace.yaml).
The [FluxInstance patch](../bootstrap/instance.yaml) removes the generated
Namespace from the Operator's build. Otherwise the Operator strips the
last-applied annotation that the Terraform provider uses to read its manifest.
Bootstrap retains the Pod Security warnings and disables Flux pruning.

The instance selects the embedded distribution. Keep its version aligned with the
[mirrored Flux release](../../images/defs/flux/images.json).
The Kustomize controller rejects remote bases. The source controller mounts
the public CA alongside the system trust store for all its sources.
The [Operator](../bootstrap/operator-web.yaml) uses the same CA to discover
Vault's OIDC provider. It watches `flux-operator-web` through the Kubernetes
API so the controller can start before Git sync installs External Secrets.
The ConfigMap name is stable because it appears in a controller patch.
When rotating the CA, roll out the Operator and source-controller to reload it.

## Prerequisites

Complete [cluster setup](../tf_setup/README.md) and check that the node is
Ready and schedulable. The node must be able to pull the
[operator](../../images/defs/flux_operator/images.json) and
[controller images](../../images/defs/flux/images.json) from Forgejo.
Merge the [platform sync root](../sync/kustomization.yaml) into `master`
before applying the instance. Flux reads that branch immediately.

The `workloads` configuration uses the existing Flux AppRole and the workload
state backend in Vault. AL reads the Kubernetes CA from the Talos record and
requests a short-lived OIDC ID token for the cluster. Terraform passes the
token to the provider as a sensitive, ephemeral input. The API endpoint
comes from [Flux DNS](../dns/dnsconfig.json).

## Verify offline

```sh
bazel test //infra/flux/bootstrap:namespace_test //infra/flux/tf:all //infra/images/defs/flux_operator:inventory_test
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/bootstrap"
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/sync"
```

Bazel stages the bootstrap overlay and all its local bases together. The
Terraform test renders the manifests and overrides Kubernetes operations.
The [platform sync](../README.md#metallb) renders the Flux registrations
separately from these Terraform resources.

## Deploy

From dev1, review the plan and the interactive apply with the workload root.

```sh
bazel run //infra/flux/tf:tf.plan
bazel run //infra/flux/tf:tf.apply
```

An empty cluster needs all 16 resources. If targets are registered,
[verify discovery](../tf_setup/README.md#service-account-discovery)
after applying the binding.

Enabling Vault login on an existing
bootstrap updates the Operator Deployment. Check the [dashboard](../README.md#operator-network-access)
separately because reconciliation continues after Terraform finishes.

In `flux-system`, verify that the `flux` FluxInstance and both `flux-system`
sync objects report `Ready=True`. Compare the GitRepository's
`status.artifact.revision` with the Kustomization's `status.lastAppliedRevision`
and the expected commit on `master`.

Before removing this root, inspect dependent resources. Deleting the
namespace or CRDs also deletes their contents.

### Transfer an existing namespace

Before the first upgrade, record the UID of `flux-system` and confirm
`fluxcd.controlplane.io/prune: disabled` on the live Namespace. This
protects it when the Operator drops it from the FluxInstance inventory.
Stop if protection is missing or the plan proposes replacement or deletion.

If the Operator already stripped the last-applied annotation, a refresh
loses the provider's original manifest. For this migration only, compare
the normal plan with the live resources and verify that the stored state
still identifies the same namespace and instance. With approval for both
in-place updates, use the bootstrap apply target with `-- -refresh=false`
once. Confirm the interactive plan changes only the Namespace metadata
and FluxInstance patches. This lets Terraform restore the annotation from
its previous state. Cancel if the original manifest is missing there too.

Wait for the new FluxInstance generation to reconcile. Check that the
namespace UID is unchanged, its last-applied annotation exists and
`_flux-system__Namespace` is absent from `status.inventory.entries`.
Run the normal plan with refresh enabled and expect no changes.
