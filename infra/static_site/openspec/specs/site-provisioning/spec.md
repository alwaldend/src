# site-provisioning Specification

## Purpose

Give the static site project its own Vault identity for provisioning.

## Requirements

### Requirement: Static site provisioning identity

The project SHALL define `src_infra_static_site` in a standalone Vault
root with bootstrap access for `global_admins` and the standard Yandex
Cloud folder policy. The shared Vault root SHALL include its entity in
`approles`.

#### Scenario: Register the project for folder creation

- **WHEN** the standalone identity exists and the shared group is reconciled
- **THEN** the existing Yandex Cloud folder configuration selects `src-infra-static-site` through group membership

### Requirement: Runtime S3 credentials

The design SHALL use the attached VM service account and Yandex Cloud
metadata for temporary IAM tokens. It SHALL require neither static keys
nor a second disk.

#### Scenario: Initialize and refresh the storage client

- **WHEN** the guest initializes its storage client
- **THEN** the client obtains a short-lived IAM token from the GCE-compatible metadata endpoint
- **AND** the client refreshes credentials without restarting the guest
- **AND** the VM disables both AWS metadata endpoints

#### Scenario: Separate bucket permissions

- **WHEN** the guest accesses Object Storage
- **THEN** it can read site content but cannot change it
- **AND** it can list, read, write and delete objects in the ACME state bucket
