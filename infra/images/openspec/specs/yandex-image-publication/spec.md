# yandex-image-publication Specification

## Purpose

Publish the pinned Fedora Cloud base disk directly to Yandex Cloud.

## Requirements

### Requirement: Private base image publication

The Images project SHALL publish the original Fedora disk without building
a guest, changing bucket access or creating temporary storage credentials.

#### Scenario: Build the publication target

- **WHEN** Bazel builds the Yandex publication rule
- **THEN** it packages the declared disk and runtime dependencies without authenticating or uploading

#### Scenario: An operator publishes the pinned disk

- **WHEN** an authorized operator runs `//infra/images/defs/fedora_cloud:publish`
- **THEN** the publisher retains the disk in the Images bucket and supplies a short-lived signed URL to Compute
- **AND** it reports the timestamped `fedora-cloud` image only after Compute confirms readiness

#### Scenario: Publication fails

- **WHEN** upload fails, Compute rejects the import or the wait expires
- **THEN** the command exits unsuccessfully without exposing the URL, credentials or provider response bodies
