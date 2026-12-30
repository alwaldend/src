## ADDED Requirements

### Requirement: Vendored Flux Operator installation

The [Flux Operator package](../../../../../third_party/io_controlplane_flux_operator/BUILD.bazel) SHALL provide the verified upstream manifest and license as tracked files and expose a local Kustomize base.

#### Scenario: Refresh upstream files

- **WHEN** a maintainer runs the package updater
- **THEN** Bazel verifies the pinned downloads and copies both files unchanged
- **AND** the freshness suite detects missing or stale outputs

#### Scenario: Build the local base

- **WHEN** Kustomize builds the checked-in directory offline
- **THEN** the base renders the upstream operator and its CRDs without deployment-specific patches or remote inputs
