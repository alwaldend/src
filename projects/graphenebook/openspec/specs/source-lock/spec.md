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
