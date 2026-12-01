## Purpose

Provide one independently runnable interface for inspecting and updating binary toolchain locks.

## ADDED Requirements

### Requirement: Inspect locks using ruleset semantics

The CLI SHALL identify the selected toolchains and matching archives and SHALL support machine-readable offline inspection.

#### Scenario: A lock contains multiple toolchains

- **WHEN** a caller inspects a lock with several registered toolchains and ordered archive actions
- **THEN** the CLI reports the toolchains and their archive identities without executing any action or modifying the lock

### Requirement: Apply exact verified releases

The CLI SHALL update requested toolchains at the exact target versions after checking publication age, input state and every configured archive.

#### Scenario: A valid subset is applied

- **WHEN** all selected targets meet the cutoff and all required asset checksums match
- **THEN** the CLI updates the selected toolchains and their matching archives together and preserves other toolchains and runtime behavior

#### Scenario: A release cannot be verified

- **WHEN** age evidence is missing, an asset is too recent, a checksum fails, or the input digest is stale
- **THEN** the CLI reports the reason, exits unsuccessfully and preserves the lock
