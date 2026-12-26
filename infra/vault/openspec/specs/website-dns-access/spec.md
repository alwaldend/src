# website-dns-access Specification

## Purpose

Website DNS automation reads its own RouterOS login through Vault's shared
policy for registered API writers.

## Requirements

### Requirement: Website DNS credential access

The website AppRole SHALL read its dedicated RouterOS credential and SHALL have no read grant for the shared RouterOS credential.

#### Scenario: Reconcile website DNS

- **WHEN** the website authenticates after provisioning
- **THEN** the dedicated path permits read and the shared path denies access

### Requirement: API writer enrollment

Vault SHALL identify writers through direct AppRole membership in
`src_infra_mikrotik_api_writer`. Each writer SHALL use its standard shared
read policy to retrieve its own login.

#### Scenario: Separate credentials

- **WHEN** printers and the website are enrolled
- **THEN** neither AppRole can read the other's MikroTik credential
