# android-build-config Specification

## Purpose

Allow native Android compilation on selected hosts without requiring an
Android installation for unrelated builds.

## Requirements

### Requirement: Root Android configuration

The root workspace SHALL add the NDK toolchains when a build enables
`--config=al_android`.

#### Scenario: Explicit selection

- **WHEN** a developer supplies the NDK and enables the profile on a native build
- **THEN** Bazel resolves the ARM64 Android compiler

#### Scenario: Independent workspace

- **WHEN** a managed account builds in a workspace without the root Android profile
- **THEN** the account configuration resolves without an Android repository
