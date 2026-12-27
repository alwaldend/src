## ADDED Requirements

### Requirement: Refresh and use shared command helpers

The repository SHALL provide one cache command derived from the declared
binaries. It SHALL populate and refresh all seven helpers from source.

#### Scenario: Refresh a populated cache

- **WHEN** a developer runs `bazel run //tools/local_tools:cache`
- **THEN** the three login helpers and the Forgejo, Harbor, PVE and Terraform backend plugins are refreshed independently of the shell installation

#### Scenario: Shared AL commands

- **WHEN** compatible binaries are cached for a direct shared command
- **THEN** the launcher, configuration generator and plugins reuse them
- **AND** missing binaries fall back independently while ordinary configuration consumers and tests retain source bindings
