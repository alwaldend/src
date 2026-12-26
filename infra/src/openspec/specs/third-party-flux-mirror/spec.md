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
