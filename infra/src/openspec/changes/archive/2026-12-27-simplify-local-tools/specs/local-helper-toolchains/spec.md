## ADDED Requirements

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
