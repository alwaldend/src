# Email DNS

## Purpose

Define the email project's DNS responsibilities for alwaldend.com and its
mail subdomains.

## Requirements

### Requirement: Email DNS ownership

Email SHALL manage Proton Mail at the apex, SimpleLogin and Yandex on their
subdomains, and the accompanying verification records in both DNS views.
The standard Email DNS root SHALL use a dedicated backend and retain
existing provider identities through a coordinated state transfer.

#### Scenario: Read the email inventory

- **WHEN** the DNS inventory is generated
- **THEN** Email owns mail routing, sender authentication and mail verification
- **AND** DNS owns the GlobalSign apex TXT record
- **AND** the website owns apex routing

#### Scenario: Reconcile unchanged records

- **WHEN** the transfer is complete and the declarations are unchanged
- **THEN** neither DNS root proposes record changes
- **AND** GlobalSign remains in the original state

### Requirement: Email DNS identity

A standalone administrative Terraform root SHALL declare `src_infra_email`.
The Email DNS root SHALL use that AppRole for its own state and read the
existing Cloudflare and RouterOS credential references.

#### Scenario: Select credentials for DNS

- **WHEN** the Email DNS stage selects its configuration
- **THEN** its backend is under the Email AppRole's namespace
- **AND** the role receives DNS credential reads for both views without cloud provisioning, SSH or PKI access
