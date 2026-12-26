# base-image-dependencies Specification

## Purpose

Resolve base image consumers without a Packer toolchain.

See [`tools/yc_image/README.md`](../../../../../tools/yc_image/README.md).

## Requirements

### Requirement: Independent base image consumers

The build SHALL resolve infrastructure base image targets independently of
Packer and its plugins.

#### Scenario: A consumer requests a pinned disk

- **WHEN** Bazel resolves the base image and its publication targets
- **THEN** the build graph requires no Packer CLI, plugin or plugin source build

### Requirement: Reusable disk publication

The repository SHALL provide a Go command for publishing prepared disks
to Yandex Cloud without project-specific image or bucket settings.

#### Scenario: Another project publishes a base disk

- **WHEN** a caller supplies a disk, family, bucket and object prefix
- **THEN** the tool uploads the selected file and registers it under that family
- **AND** the caller does not need to depend on infrastructure packages
