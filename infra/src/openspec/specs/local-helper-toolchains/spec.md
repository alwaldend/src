# local-helper-toolchains Specification

## Purpose

Let developers reuse explicitly installed repository helpers when running local
commands across worktrees.

## Requirements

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

### Requirement: Declare local binaries through a common interface

The root workspace SHALL expose `local_tools_binary` in `//tools/local_tools:defs.bzl`
and associate each binary with its declared Bazel target.

#### Scenario: An owner declares multiple tools

- **WHEN** a BUILD package declares two local tools with independent source targets
- **THEN** each uses its own toolchain and installer through the same macro
- **AND** neither declaration requires loading a generated macro under a new name

#### Scenario: An unconfigured checkout

- **WHEN** the host supplies no absolute `LOCAL_TOOL_DIR`
- **THEN** Bazel selects source without inspecting home or search paths

#### Scenario: Source validation

- **WHEN** the host supplies local tools and a test generates ordinary AL configuration
- **THEN** the configuration action continues to use the checkout's AL

### Requirement: Separate cached binaries from shell commands

Local tool installers SHALL default to `~/.cache/alwaldend/tools` and preserve
the standalone shell installation of AL.

#### Scenario: Refresh a cached tool

- **WHEN** a developer refreshes a Bazel helper
- **THEN** only the requested standalone binary in the cache is replaced
- **AND** the existing shell command in `~/.local/bin` remains unchanged

### Requirement: Recover after a cache repair

Bazel SHALL reuse a helper refreshed by its cache installer after an
unreadable entry caused source fallback. Readability SHALL reflect the
developer's access even when another account owns the file.

#### Scenario: An unreadable helper is reinstalled

- **WHEN** a developer runs its cache installer against the same directory
- **THEN** the next invocation can select the refreshed executable

#### Scenario: A different account owns the original executable

- **WHEN** only the owner can read a helper and the developer replaces it
- **THEN** the cache signals the repair even if the filename stays the same

### Requirement: Refresh and use shared command helpers

The repository SHALL provide one cache command derived from the declared
binaries. It SHALL populate and refresh every registered helper from source.

#### Scenario: Refresh a populated cache

- **WHEN** a developer runs `bazel run //tools/local_tools:cache`
- **THEN** the login helpers, shared plugins and Terraform runner are refreshed independently of the shell installation

#### Scenario: Shared AL commands

- **WHEN** compatible binaries are cached for a direct shared command
- **THEN** the launcher, configuration generator and plugins reuse them
- **AND** missing binaries fall back independently while ordinary configuration consumers and tests retain source bindings

#### Scenario: Cached Terraform launcher

- **WHEN** a developer builds a shared Terraform command with every required helper cached
- **THEN** the command uses the cached runner without resolving Go or LLVM for those helpers
- **AND** the checkout still supplies the command configuration and declared provider archives
