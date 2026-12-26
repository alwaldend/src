# runner-cache-export Specification

## Purpose

Provide private encrypted AppRole storage with independently managed lifecycles.

## Requirements

### Requirement: AppRole accounts

The shared NAS root SHALL create one SMB account for each identity in Vault's
truenas_admins and truenas_user groups. Only the administrator group SHALL grant
FULL_ADMIN. Passwords SHALL contain 64 generated characters and one rotation
version SHALL update generation and NAS together. Each AppRole SHALL read only
its own published NAS credential through the existing shared-read policy.

#### Scenario: Add a NAS group member

- **WHEN** a new identity belongs to either canonical NAS group
- **THEN** the shared root provisions its account and publishes its credential
- **AND** development namespace ownership remains in the development NAS root

### Requirement: Independently managed AppRole storage

The shared TrueNAS root SHALL own the encrypted parent and provision
AppRole namespaces except for the development namespace. The development
NAS root SHALL retain its namespace, runner cache, ACLs and shares in its own
Terraform state with independent plan and apply targets. These roots SHALL
use NAS operator authentication without exposing the API credential to the
development AppRole. The development root SHALL require no Terraform input
variables or remote-state dependency.

#### Scenario: Plan development storage independently

- **WHEN** the development NAS project's plan target is selected
- **THEN** it selects only its own backend and owns its namespace and runner_cache
- **AND** the shared NAS root and other AppRole states are outside that plan

#### Scenario: Use the cache account

- **WHEN** XCP-ng accesses the development namespace using its own NAS account
- **THEN** its named grant permits traversal to the cache and modification there
- **AND** it cannot connect to the namespace share without an explicit MODIFY grant
- **AND** SMB encryption is required by the shared NAS transport settings
