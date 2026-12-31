# source-lock Specification

## Purpose

Keep the GrapheneBook Android source selection stable across builds.

## Requirements

### Requirement: Manifest refresh

The update target SHALL generate the same lock from the same manifest commit.

#### Scenario: Release refresh

- **WHEN** an update runs twice against a pinned release
- **THEN** the generated XML is identical and every project has a full commit ID

#### Scenario: Local manifest changes

- **WHEN** the native Repo configuration selects a different release
- **THEN** the freshness test fails until the shared update command regenerates the lock

### Requirement: Kernel release lock

GrapheneBook SHALL derive its kernel source revision from a checked-in Repo
lock generated from the matching GrapheneOS kernel release manifest.

#### Scenario: Refresh the kernel source

- **WHEN** a developer updates the kernel lock
- **THEN** it contains only the common kernel project with its full commit ID
- **AND** the Android platform lock remains unchanged
