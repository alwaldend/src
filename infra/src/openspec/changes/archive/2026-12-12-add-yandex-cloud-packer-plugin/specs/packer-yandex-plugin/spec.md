## Purpose

Provide a reproducible Yandex Compute Cloud builder for Packer image templates
in the repository.

## ADDED Requirements

### Requirement: Pinned Yandex plugin for Packer

The repository SHALL provide a Bazel target that resolves a checksum-pinned
Yandex plugin executable on Linux x86-64 and ARM64.

#### Scenario: Packer discovers the Bazel-built plugin

- **WHEN** a consumer builds the plugin and installs it locally under
  `github.com/hashicorp/yandex`
- **THEN** Packer discovers the pinned version for a template requiring that
  source address
