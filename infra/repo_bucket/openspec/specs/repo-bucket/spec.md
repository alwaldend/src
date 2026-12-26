# repo-bucket Specification

## Purpose

Keep repository objects private, encrypted and protected from overwrites.

## Requirements

### Requirement: Protect repository objects

The bucket SHALL suspend native versioning and enable default server-side encryption with a
dedicated KMS key. Anonymous access SHALL be disabled.

#### Scenario: Limit bucket capacity

- **WHEN** Terraform provisions the repository bucket
- **THEN** the maximum bucket size is 1 TB (1,000,000,000,000 bytes)

#### Scenario: Replace an existing object

- **WHEN** a writer attempts to replace an existing object
- **THEN** the write is rejected and the original bytes remain available

#### Scenario: Anonymous request

- **WHEN** a client makes an unsigned request without credentials
- **THEN** the bucket denies object reads, listings and configuration reads

### Requirement: Isolate storage administration

The Terraform root SHALL use the repository bucket's own Vault AppRole,
folder credentials and state.

#### Scenario: Authenticate the storage root

- **WHEN** the operator selects the bucket Terraform target
- **THEN** it uses the `src_infra_repo_bucket` identity and the
  `src-infra-repo-bucket` folder

### Requirement: Scope direct S3 access

The reader group SHALL initially contain only `src_infra_dev` for the host mounts. Members SHALL receive read-only access
to all object paths and versions. Global admins SHALL be able to read and
create fresh objects at all paths. Both credentials SHALL work with the bucket key.

#### Scenario: Opt in a reader

- **WHEN** an operator adds a Vault identity to the reader group
- **THEN** it can retrieve the reader credential and read encrypted objects
- **AND** the reader credential cannot upload or delete objects

#### Scenario: Keep unrelated AppRoles out

- **WHEN** an AppRole belongs only to the general `approles` group
- **THEN** it receives neither S3 credential

#### Scenario: Administrator uploads

- **WHEN** a member of `global_admins` uses the administrator S3 credential
- **THEN** it can create new objects and read at the root and under every prefix

### Requirement: Isolate project uploads

Each project writer SHALL receive its own credential with uploads scoped to its repository prefix.

#### Scenario: Publish a project asset

- **WHEN** a project writer authenticates
- **THEN** it may upload encrypted objects only below its configured directory
- **AND** it cannot obtain another project's credential
