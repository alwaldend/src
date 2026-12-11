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
