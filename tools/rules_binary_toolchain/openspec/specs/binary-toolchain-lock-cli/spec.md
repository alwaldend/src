# binary-toolchain-lock-cli Specification

## Purpose

The binary toolchain CLI creates, inspects, edits and validates local
toolchain locks offline.

## Requirements

### Requirement: Manage local locks offline

The `binary_toolchain` CLI SHALL create, inspect and validate local lockfiles and return JSON without contacting a publisher or executing archive actions.

#### Scenario: Initialize an empty lock

- **WHEN** a caller uses `init --lock FILE` with an unused path
- **THEN** the CLI writes a valid lock with empty toolchain and archive lists

#### Scenario: Initialize an existing path

- **WHEN** the destination already exists
- **THEN** `init` fails and preserves its contents

#### Scenario: Inspect a lock from any publisher

- **WHEN** a caller inspects a valid lock for an arbitrary publisher
- **THEN** the result identifies its digest and inventory offline

### Requirement: Read and edit complete toolchain groups

The CLI SHALL support `get`, `put`, and `remove` by toolchain name, preserving unrelated groups and checking an optional expected destination digest before a mutation.

#### Scenario: Transfer a group with historical archives

- **WHEN** a caller passes the bundle from `get` to `put` in another lock
- **THEN** the destination contains the selected toolchain and all its archives, including historical versions and ordered actions

#### Scenario: Remove a group

- **WHEN** a caller removes a toolchain
- **THEN** its record and all archives for its name are removed, and the other groups are preserved

#### Scenario: Reject an invalid edit

- **WHEN** a proposed bundle fails validation or the supplied digest differs from the destination
- **THEN** the command exits unsuccessfully and preserves the original lock
