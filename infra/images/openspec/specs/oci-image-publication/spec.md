# oci-image-publication Specification

## Purpose

The Images project pins upstream OCI images and publishes each mirror through
its own target using the shared Images identity.

## Requirements

### Requirement: Publish upstream OCI images

Images SHALL own each mirrored OCI image pin and provide one publication
target per definition using the Images identity.

#### Scenario: Build the publication target

- **WHEN** Bazel builds the OCI publication rule
- **THEN** it packages the selected inventory, mirror command and ORAS without contacting a registry

#### Scenario: An operator mirrors a release

- **WHEN** an operator runs the `:publish` target for a selected package
- **THEN** the mirror preserves its pinned image digests and platform entries
- **AND** the transfer does not include Helm charts
