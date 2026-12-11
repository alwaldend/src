## ADDED Requirements

### Requirement: Reproducible Packer dependencies

The repository SHALL provide Bazel targets for the Packer CLI and Vates plugin
for XCP-ng using checksum-pinned release archives.

#### Scenario: Resolve Packer dependencies

- **WHEN** a repository consumer builds the Packer and Vates plugin targets on a supported execution platform
- **THEN** Bazel provides the pinned Packer CLI and the matching platform's plugin executable
