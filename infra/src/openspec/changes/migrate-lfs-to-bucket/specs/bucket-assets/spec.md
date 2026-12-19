## ADDED Requirements

### Requirement: Retrieve pinned assets

A repository asset SHALL use `src/<path>/<name>.<sha256>.<extension>` where `<path>` includes the full filename. Repository CI SHALL consume the digest-pinned bucket assets without Git LFS.

#### Scenario: Build a target with an asset

- **WHEN** a target requests an uncached asset
- **THEN** Bazel SHALL fetch that asset from the mount and verify its SHA-256
- **AND** missing or incorrect bytes SHALL fail the fetch

#### Scenario: Work without bucket access

- **WHEN** a developer checks out the repository or builds an unrelated target
- **THEN** no bucket assets SHALL be required in the checkout
