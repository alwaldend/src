# manifest-checkout Specification

## Purpose

Fetch a repeatable multi-project Android source tree using the upstream Repo client.

## Requirements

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

### Requirement: Patched checkout identity

Repo SHALL apply declared patches after verifying the upstream commits and export a checkout identity covering the manifest and ordered patch contents.

#### Scenario: Local patch changes

- **WHEN** a caller changes a patch while retaining the upstream revisions
- **THEN** the patched files and checkout identity change while manifest.xml stays unchanged

### Requirement: Select projects from a pinned child

The rule SHALL use Repo group selection when a child declares default groups
and otherwise keep all projects. A project BUILD overlay SHALL target a
verified checkout path.

#### Scenario: Select a project by name

- **WHEN** a child selects one project by its name group
- **THEN** the lock includes only that project and sync skips unrelated projects
- **AND** an overlay for its path can expose files inside the project

#### Scenario: Unknown project path

- **WHEN** a project overlay names a path missing from the lock
- **THEN** checkout fails without writing the overlay

### Requirement: Verified file overlays

A Repo checkout SHALL verify the integrity of overlay files before applying
local patches and include their paths and digests in the checkout identity.

#### Scenario: Apply a backport

- **WHEN** a caller supplies a file from another revision for a locked project
- **THEN** local patches operate on the downloaded file
- **AND** the upstream lock remains unchanged

#### Scenario: Invalid overlay

- **WHEN** a file lies outside the selected project or its digest is wrong
- **THEN** checkout fails

### Requirement: Manual lock selection

The Repo lock macro SHALL support manual selection for the complete
set of lock targets.

#### Scenario: Explicit lock maintenance

- **WHEN** a caller supplies the manual tag
- **THEN** wildcard builds and tests skip the lock, updater and freshness checks
- **AND** developers can still select those targets by name
