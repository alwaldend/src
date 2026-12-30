# Third-party Flux mirror

## Purpose

Mirror pinned Flux and Flux Operator artifacts into Forgejo using the third-party publication workflow.

See [`third_party/io_fluxcd_flux/BUILD.bazel`](../../../../../third_party/io_fluxcd_flux/BUILD.bazel).

## Requirements

### Requirement: Flux artifact mirroring

The third-party packages SHALL mirror the pinned Flux and Flux Operator
charts. Images SHALL mirror their OCI images through a single publication
target per definition. Each owner SHALL use its own AppRole for publication.

#### Scenario: Publish an existing local mirror

- **WHEN** an operator runs a chart push target
- **THEN** the corresponding archive is published to the Helm registry without OCI login

#### Scenario: Publish the images independently

- **WHEN** an operator runs an Images publication target
- **THEN** image manifests retain their upstream digests and platform entries
- **AND** no chart archive is required

### Requirement: Vendored Flux Operator installation

The [Flux Operator package](../../../../../third_party/io_controlplane_flux_operator/BUILD.bazel) SHALL provide the verified upstream manifest and license as tracked files and expose a local Kustomize base.

#### Scenario: Refresh upstream files

- **WHEN** a maintainer runs the package updater
- **THEN** Bazel verifies the pinned downloads and copies both files unchanged
- **AND** the freshness suite detects missing or stale outputs

#### Scenario: Build the local base

- **WHEN** Kustomize builds the checked-in directory offline
- **THEN** the base renders the upstream operator and its CRDs without deployment-specific patches or remote inputs
