## ADDED Requirements

### Requirement: Provision a Nanos website VM with persistent TLS state

The project SHALL provision a Nanos guest and a persistent TFS state disk on its dedicated XCP-ng storage using the project's scoped XO identity.

#### Scenario: The website VM boots

- **WHEN** the Bazel deploy target supplies a verified VHD to a VM provisioned with its labeled state disk
- **THEN** the VM SHALL have both disks attached before start and the guest SHALL serve HTTPS using its state disk as the ACME cache

#### Scenario: Provisioning is retried

- **WHEN** provisioning encounters an existing owned VM or disk
- **THEN** it SHALL reuse matching objects without overwriting the persistent disk or creating duplicates

#### Scenario: The website boot image changes

- **WHEN** the operator deploys a verified boot VHD with a new digest through Bazel
- **THEN** the helper SHALL replace the boot attachment and retain the same state disk and previous boot VHD

#### Scenario: Release the image independently

- **WHEN** the operator builds or deploys a website VHD
- **THEN** the artifact workflow SHALL operate independently of Terraform and releasing a new image SHALL leave the infrastructure configuration unchanged

#### Scenario: Serve the permanent local website

- **WHEN** a DC1 client requests `alwaldend.com` or `www.alwaldend.com` over HTTPS
- **THEN** the VM SHALL serve the apex and permanently redirect the `www` alias to the apex, preserving the path and query
