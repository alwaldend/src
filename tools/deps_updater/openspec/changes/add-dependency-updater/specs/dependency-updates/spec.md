## Purpose

Give maintainers a workspace-aware way to report available versions and apply a dependency update plan.

## ADDED Requirements

### Requirement: Configure manager discovery scope

The updater SHALL read manager directory roots and the repository release-age
policy from `tools/deps_updater/config.json`. Each entry in `managers` SHALL select
the named manager's recursive repository-relative directories. The value
`"."` SHALL select the whole checkout.

#### Scenario: Discover a lock added under a configured root

- **WHEN** a new lock satisfies a manager's discovery rules in a configured directory or one of its descendants
- **THEN** the next report or bare update discovers the lock with the existing configuration

#### Scenario: Disable a manager

- **WHEN** a manager is omitted from `managers` or assigned an empty array
- **THEN** the updater skips that manager, including when an empty `managers` object disables every manager

### Requirement: Report dependency versions

`report` SHALL report the workspace and available version information for supported direct dependencies without modifying dependency declarations or generated locks.

#### Scenario: The same dependency appears in two workspaces

- **WHEN** a maintainer checks two independently locked workspaces
- **THEN** the report identifies each workspace and its own declared and resolved versions

#### Scenario: An upstream lookup fails

- **WHEN** discovery during `report` or bare `update` cannot obtain version information
- **THEN** the invoked command identifies the failed lookup and exits unsuccessfully, preserving the checkout and any existing plan file

#### Scenario: Save a plan

- **WHEN** a maintainer runs `report --plan FILE`
- **THEN** the named file records each eligible workspace, dependency, expected current state, and exact target version for use by `update`

#### Scenario: Discover a newly registered GitHub binary toolchain

- **WHEN** a registered toolchain in scope has active actions naming assets from a single GitHub release
- **THEN** the updater derives the repository, tag pattern and asset names from those actions and looks for eligible releases
- **AND** the report explains any mapping or eligibility issue that prevents scheduling an update

### Requirement: Delegate native operations

The coordinator SHALL use the supported owner CLI and resolver for inspection and updates. Binary lock inspection and edits SHALL use the independently runnable offline ruleset CLI. The coordinator and its publisher integrations SHALL own release selection, publication checks, fetch caching, and asset verification.

#### Scenario: Update a binary toolchain

- **WHEN** a plan selects an exact version of a supported binary toolchain
- **THEN** the coordinator verifies the release and assets, passes the complete named group to the offline editor, and validates the staged lock before applying it
- **AND** the update preserves historical archives and unrelated toolchains

#### Scenario: Update an npm dependency

- **WHEN** a plan selects an exact version in a supported pnpm workspace
- **THEN** the coordinator invokes that workspace's pinned pnpm to perform the update and verify the resulting lock

### Requirement: Enforce minimum release age

The repository default SHALL be 168 hours (seven days). The configuration
SHALL express the default and workspace overrides in whole hours. The updater
SHALL enforce the effective floor during discovery and verify newly selected
versions before accepting an update, including replay of a supplied plan.

#### Scenario: A newer release falls inside the waiting period

- **WHEN** a stable candidate is too young and an older eligible upgrade exists
- **THEN** the report selects the older eligible upgrade

#### Scenario: Native enforcement is unavailable or incomplete

- **WHEN** the owner cannot establish that a newly selected release meets the effective cutoff
- **THEN** the updater verifies authoritative publication evidence and excludes an unverifiable candidate from the plan

#### Scenario: Supplied plan violates current policy

- **WHEN** a supplied target is too young or its age cannot be established
- **THEN** update fails the batch before modifying the checkout

### Requirement: Reuse completed fetches across restarts

Both commands SHALL share a local cache for release metadata, checksums, and verified toolchain downloads. Each entry SHALL expire 24 hours after its successful fetch.

#### Scenario: Resume a binary toolchain update

- **WHEN** a process restarts within 24 hours after fetching release metadata, checksums, and one or more verified assets
- **THEN** it reuses those entries and fetches only missing or unusable inputs required for the plan

#### Scenario: Cached data expires

- **WHEN** an entry is at least 24 hours old, even if it was recently read
- **THEN** the next operation needing it fetches it again and reports a failure if the refresh fails

#### Scenario: Incomplete or corrupt asset

- **WHEN** an interrupted download left partial bytes or a cached asset fails checksum verification
- **THEN** the command obtains a complete verified asset before using it for an update

### Requirement: Apply the dependency update plan

`update` SHALL apply all entries in its plan as one batch through the owning workflows, including the lockfile and derived changes required by those entries.

#### Scenario: Generate and apply the default plan

- **WHEN** a maintainer runs `update` without a plan and multiple supported workspaces have eligible updates
- **THEN** it generates the same plan that `report` would produce from those inputs and applies every entry in that invocation

#### Scenario: Apply a supplied subset

- **WHEN** a supplied plan contains a subset of eligible dependencies and newer versions have since appeared upstream
- **THEN** `update --plan FILE` applies exactly the listed direct updates at their recorded versions

#### Scenario: Supplied plan cannot be applied

- **WHEN** an explicitly named plan is missing, invalid, or its expected current state no longer matches the checkout
- **THEN** the command exits unsuccessfully before applying any updates

#### Scenario: A saved plan includes an owner removed from scope

- **WHEN** the current configuration excludes a planned lock or disables its manager
- **THEN** the command rejects the entire plan before editing any locks

#### Scenario: Empty plan

- **WHEN** a supplied or freshly generated plan contains no entries
- **THEN** the command succeeds with an empty diff

#### Scenario: A workspace fails verification

- **WHEN** any workspace in the batch fails resolution or integrity verification
- **THEN** the command reports the failure and preserves the original checkout across all workspaces
