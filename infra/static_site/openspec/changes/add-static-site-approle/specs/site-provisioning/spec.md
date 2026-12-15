## Purpose

Give the static site project its own Vault identity for provisioning.

## ADDED Requirements

### Requirement: Static site provisioning identity

The project SHALL define `src_infra_static_site` in a standalone Vault
root with bootstrap access for `global_admins` and the standard Yandex
Cloud folder policy. The shared Vault root SHALL include its entity in
`approles`.

#### Scenario: Register the project for folder creation

- **WHEN** the standalone identity exists and the shared group is reconciled
- **THEN** the existing Yandex Cloud folder configuration selects `src-infra-static-site` through group membership

### Requirement: Management access boundary

The project documentation SHALL require mutual TLS for every Caddy admin
API route and prohibit unauthenticated admin listeners.

#### Scenario: Check the hosting design before implementation

- **WHEN** an operator reviews the administration requirements
- **THEN** the design rejects requests with missing or untrusted client certificates on every admin route
- **AND** an authorized management client with a valid certificate can access the API
- **AND** public site visitors need no client certificate

### Requirement: Runtime S3 credentials

The design SHALL use the attached VM service account and Yandex Cloud
IMDSv2 for temporary S3 credentials. It SHALL require neither static keys
nor a second disk.

#### Scenario: Initialize and refresh both storage clients

- **WHEN** Caddy initializes its storage clients
- **THEN** the website and ACME clients obtain temporary credentials through IMDSv2
- **AND** both clients refresh credentials without restarting Caddy
- **AND** the VM disables IMDSv1 so it cannot supply fallback credentials

#### Scenario: Separate bucket permissions

- **WHEN** the guest accesses Object Storage
- **THEN** it can read site content but cannot change it
- **AND** it can list, read, write and delete objects in the ACME state bucket
