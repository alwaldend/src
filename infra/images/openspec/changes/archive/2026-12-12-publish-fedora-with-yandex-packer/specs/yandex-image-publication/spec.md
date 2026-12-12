## Purpose

Publish a pinned Fedora disk as a Yandex Compute Cloud image.

## ADDED Requirements

### Requirement: Publish Fedora Cloud with Packer

The Images project SHALL use the pinned Yandex Packer plugin to import the
Fedora Cloud disk from the Images project bucket. Packer and Terraform SHALL
use the Images AppRole and its cloud account. Terraform SHALL keep bucket
state in the Images namespace.

#### Scenario: An operator publishes Fedora Cloud

- **WHEN** an authorized operator runs `//infra/images/publish:deploy_yc`
- **THEN** Packer uploads the pinned QCOW2 disk and creates a Compute Cloud image
- **AND** the uploaded disk remains in the bucket

#### Scenario: Compute reads a private disk

- **WHEN** Packer imports a local disk through the encrypted bucket
- **THEN** Compute receives a time-limited signed URL and the bucket stays private
- **AND** diagnostic messages and artifact metadata exclude the signed query

#### Scenario: An import fails after upload

- **WHEN** Compute rejects the disk after the upload succeeds
- **THEN** publication fails and leaves no temporary access key behind
- **AND** the uploaded disk and managed publishing key remain available
