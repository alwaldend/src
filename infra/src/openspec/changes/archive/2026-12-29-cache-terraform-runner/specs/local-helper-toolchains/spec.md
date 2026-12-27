## MODIFIED Requirements

### Requirement: Refresh and use shared command helpers

The repository SHALL provide one cache command derived from the declared
binaries. It SHALL populate and refresh every registered helper from source.

#### Scenario: Refresh a populated cache

- **WHEN** a developer runs `bazel run //tools/local_tools:cache`
- **THEN** the login helpers, shared plugins and Terraform runner are refreshed independently of the shell installation

#### Scenario: Shared AL commands

- **WHEN** compatible binaries are cached for a direct shared command
- **THEN** the launcher, configuration generator and plugins reuse them
- **AND** missing binaries fall back independently while ordinary configuration consumers and tests retain source bindings

#### Scenario: Cached Terraform launcher

- **WHEN** a developer builds a shared Terraform command with every required helper cached
- **THEN** the command uses the cached runner without resolving Go or LLVM for those helpers
- **AND** the checkout still supplies the command configuration and declared provider archives
