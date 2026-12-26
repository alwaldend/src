# bucket-assets Specification

## Purpose

Repository builds and CI retrieve assets from the bucket by path and SHA-256
digest without requiring Git LFS.

See [`tools/rclone/extensions.bzl`](../../../../../tools/rclone/extensions.bzl).

## Requirements

### Requirement: Retrieve pinned assets

Repository CI SHALL retrieve digest-pinned bucket assets on demand through the
repository rclone extension without relying on Git LFS. The extension SHALL
derive each immutable key from the checkout-relative asset path and SHA-256
integrity value.

#### Scenario: Build a target with an asset

- **WHEN** a target requests an uncached asset
- **THEN** Bazel SHALL fetch that asset with the pinned rclone client and
  verify its SHA-256
- **AND** missing or incorrect bytes SHALL fail the fetch

#### Scenario: Work without bucket access

- **WHEN** a developer checks out the repository or builds an unrelated target
- **THEN** no bucket assets SHALL be required in the checkout
