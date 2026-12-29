## Purpose

Let developers reuse explicitly installed repository helpers when running local
commands across worktrees.

## ADDED Requirements

### Requirement: Select standalone helper toolchains

The root workspace SHALL generate a Bazel toolchain per declared helper and
prefer the installed executable on a matching development platform. Installation
SHALL be explicit and use the source target.

#### Scenario: Local installation changes

- **WHEN** a developer installs, replaces or removes a helper
- **THEN** the next invocation uses the current installation or falls back to source if absent

#### Scenario: Reproducible build

- **WHEN** CI, a release, a source-only build or an incompatible platform selects a helper
- **THEN** selection uses the source implementation regardless of local installation

### Requirement: Run certificate login using installed helpers

The certificate login wrapper SHALL retain workspace-managed configuration,
arguments and CA files while supporting standalone helper installations.

#### Scenario: All login helpers are installed

- **WHEN** the developer runs certificate login with all compatible helpers installed
- **THEN** the command starts without building those helpers or resolving their Go and LLVM compilers
- **AND** no cached runfiles tree is required
