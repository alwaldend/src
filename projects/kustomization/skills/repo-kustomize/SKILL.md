---
name: repo-kustomize
description: >-
  Prepare and review Kubernetes deployments with Kustomize, manifests
  vendored through Bazel and Vault-backed ExternalSecrets. Use for
  first-party bases, overlays, upstream updates and Terraform bootstrap
  secrets. Use repo-infra for Flux targets and repo-helm for maintenance
  of existing Helm releases.
---

# Deploy with Kustomize

Use Kustomize with vendored manifests for new Kubernetes deployments.
Helm is deprecated in this repository. Leave existing releases with their
current owner unless a migration is requested.

## Choose the owner

- Keep first-party bases, overlays, patches and local resources in
  `projects/kustomization/`. Group them by component. Use a separate
  directory for each independently deployed overlay, for example
  `projects/kustomization/harbor/registry/`. Share a base when multiple
  overlays need the same resources.
- Keep upstream YAML, its Bazel pin and a local base together in
  `third_party/<package>/`. For release files use `http_file` and
  `write_source_files`. Follow the [Flux Operator example](references/vendoring.md)
  to refresh the files and run the freshness suite.
- For remote deployments, follow `repo-infra` to register a Flux
  `Kustomization` in `infra/flux/sync/`. Set its `spec.path` to the project
  overlay. Keep the target and deployment identity under platform control.
  Never include the workload overlay in the hub's own resource list.

## Build the overlay

**Never use remote resources in a Kustomization.** Every input must be
checked into this repository and referenced by a local path. This applies
recursively to resources, bases, components, patches and generator inputs.
Git references and HTTP URLs are forbidden even when pinned to a commit or
release. Vendor every upstream dependency through Bazel in `third_party/`
before using it.

Declare `kustomization.yaml` explicitly. List the local base **directory**
in `resources`, using a relative path from the overlay. For the registry
example the path would be `../../../../third_party/<package>`. Keep the
upstream snapshot unchanged. Use `images` for digest-pinned mirror
references and targeted `patches` for local changes. Check namespaces,
selectors, service accounts and any cluster-scoped resources after rendering.

Follow the references in every nested Kustomization. Check that the Git
artifact includes the full tree, especially `third_party/`. Build offline
without Helm inflation, executable plugins or reconciliation-time downloads.

## Deliver secrets from Vault

Use `repo-secrets` for Vault access and credential handling. Keep only
references in Git. Never put credential values in patches, `secretGenerator`,
test fixtures or rendered examples.

**Workloads.** Declare an [ExternalSecret](https://external-secrets.io/latest/api/externalsecret/)
in the workload namespace on the destination cluster. Verify that External
Secrets Operator, its CRDs and a [Vault-backed store](https://external-secrets.io/latest/provider/hashicorp-vault/)
are ready there. Use a scoped Vault role and reference the store in
`spec.secretStoreRef`. Prefer a namespaced `SecretStore`.

Map each Vault key and property through `spec.data[].remoteRef` to the
Kubernetes key in `secretKey`. Set `spec.target.name` to the Secret name
consumed by the workload. Check that the consumer references those exact
names and keys. Let the operator own the generated Secret.

For example, this mapping supplies the `password` key of `app-db`. Use the
store and Vault path for the destination and set the namespace in the overlay.

```yaml
apiVersion: external-secrets.io/v1
kind: ExternalSecret
metadata:
  name: app-db
spec:
  secretStoreRef:
    kind: SecretStore
    name: vault
  target:
    name: app-db
  data:
    - secretKey: password
      remoteRef:
        key: apps/example/db
        property: password
```

**Bootstrap.** If the credential must exist before External Secrets can
reconcile, supply it from Vault through the owning Terraform root. For
example, a credential needed for Flux to start its first sync cannot depend
on a controller installed by that sync. Use the project's AL injection
flow and mark inputs sensitive. Follow `repo-infra` to check Terraform
state access. Redaction alone does not protect state.
Keep one writer per Secret. Plan an explicit ownership transfer before
switching a bootstrap Secret to External Secrets.

## Verify offline

Run the pinned renderer from the repository root with the actual overlay path.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kustomization/harbor/registry"
```

Inspect the rendered resources and the upgrade diff, including deletions,
image digests, RBAC and Secret references. Render the hub separately for
Flux changes. In Bazel tests, stage the overlay and base with the same
relative paths and copy runfile symlinks to regular files if needed.
Keep Kustomize's load restrictions enabled. Rendering cannot establish
Vault access or controller readiness.
