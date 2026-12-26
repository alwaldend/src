# website-dns-account Specification

## Purpose

MikroTik provisions separate DNS accounts from Vault group membership and
retains credentials for users who remain enrolled.

## Requirements

### Requirement: Website DNS account

The accounts root SHALL provision an independent website DNS login and retain its generated password across ordinary plans.

#### Scenario: Reconcile website DNS

- **WHEN** the website authenticates after provisioning
- **THEN** the website login works and reconciliation preserves the printers account and both passwords

### Requirement: Membership reconciliation

The accounts root SHALL use direct members of the Vault API writer group to
maintain separate RouterOS logins in one group. It SHALL preserve the login
and password of members who remain enrolled.

#### Scenario: Remove one writer

- **WHEN** a member is removed in Vault and the accounts root is applied
- **THEN** its login and current credential are removed
- **AND** other members retain their accounts

#### Scenario: Resolve conflicting login names

- **WHEN** two members would receive the same RouterOS login
- **THEN** the accounts plan fails

### Requirement: Independent provisioning identity

The MikroTik project SHALL own its Vault AppRole and local policies in a
separate Terraform root. Shared Vault SHALL retain cross-project membership.

#### Scenario: Reconcile after transferring ownership

- **WHEN** the provisioner authenticates after the state transfer
- **THEN** the accounts plan preserves existing logins and credentials
