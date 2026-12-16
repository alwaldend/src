## Purpose

Fetch a repeatable multi-project Android source tree using the upstream Repo client.

## ADDED Requirements

### Requirement: Locked checkout

The rule SHALL accept only a standalone lock with explicit Git commit IDs,
verify the synchronized revisions and remove checkout metadata before
declaring the repository reproducible.

#### Scenario: Upstream moves

- **WHEN** a project branch advances between independent fetches of the same lock
- **THEN** both trees contain the same pinned files and links without Git or Repo metadata

#### Scenario: Mutable input

- **WHEN** a project revision is missing or symbolic
- **THEN** the fetch fails before synchronization

#### Scenario: Failed synchronization

- **WHEN** a locked project cannot be fetched
- **THEN** the repository fails to materialize

### Requirement: Native manifest configuration

The extension SHALL use Repo to fetch a pinned child from native manifest
files and check the result against the committed lock before syncing.

#### Scenario: Child manifest

- **WHEN** a parent declares a remote submanifest by commit
- **THEN** the generated lock contains the child projects relative to the Android root

#### Scenario: Stale lock

- **WHEN** the effective manifest differs from the checked-in lock
- **THEN** the checkout fails before sync and the lock update remains runnable
