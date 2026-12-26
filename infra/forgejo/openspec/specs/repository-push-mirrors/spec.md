# repository-push-mirrors Specification

## Purpose

Maintain GitHub and GitLab copies of the primary Forgejo src repository
through native HTTPS push mirrors.

## Requirements

### Requirement: Terraform bootstrap of native HTTPS push mirrors

Terraform SHALL bootstrap the configured push mirrors through the Forgejo
API. HTTPS entries SHALL transfer Git LFS with dedicated Vault-backed
credentials, synchronize on commits, and use an eight-hour interval.

#### Scenario: Adopt a matching mirror

- **WHEN** the expected HTTPS mirror is already configured
- **THEN** Terraform bootstrap verifies the entry without mutating the API
- **AND** the runtime keeps its existing mirror identity

#### Scenario: Reject unsafe native activation

- **WHEN** the configured trunk is missing or a destination ref differs from Forgejo without an allowed fast-forward
- **THEN** bootstrap refuses to activate the mirror

#### Scenario: Activate a catalog entry with a Vault-provided destination

- **WHEN** Vault supplies an HTTPS clone URL and a dedicated project token for a configured GitLab destination
- **THEN** Forgejo reconciles the mirror with access to the configured destination
- **AND** the ref preflight accepts an older destination trunk only when it is an ancestor of the source trunk

#### Scenario: Keep mirror credentials out of state

- **WHEN** the bootstrap needs a destination password
- **THEN** it reads the dedicated Vault field inside the packaged process
- **AND** the password does not appear in the Forgejo root's Terraform state or command arguments

#### Scenario: Remove a mirror from the catalog

- **WHEN** Terraform destroys a mirror instance because its catalog key was removed
- **THEN** the destroy-time command removes the matching Forgejo mirror using the selectors saved in state
- **AND** a retry succeeds if that mirror has already been removed

### Requirement: Restrict mirrored refs

Configured push mirrors SHALL synchronize the catalog's default branch,
branches under `releases/`, and all tags.

#### Scenario: Reconcile an unfiltered mirror

- **WHEN** an existing HTTPS mirror has the expected destination and schedule but no branch filter
- **THEN** Terraform replaces the mirror with the configured filter after the ref preflight passes
- **AND** the next Forgejo synchronization prunes previously mirrored development branches from the destination
