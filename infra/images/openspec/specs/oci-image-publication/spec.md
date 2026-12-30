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

### Requirement: Compress worker layers by default

Shared worker packaging SHALL default to Zstandard compression for newly assembled worker layers and preserve imported base layers.

#### Scenario: Build a worker with default compression

- **WHEN** a worker packages its own files with default compression
- **THEN** the worker manifest SHALL describe those layers as Zstandard and their uncompressed digests SHALL match the tar payloads

### Requirement: Harbor registry image mirrors

Images SHALL provide a digest-pinned publication inventory for the enabled components of the Harbor registry chart.

#### Scenario: Stage the registry images

- **WHEN** a maintainer builds the Harbor publication target
- **THEN** the inventory covers all images used by the registry chart
- **AND** the build does not publish images
