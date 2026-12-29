## Purpose

Let the managed development workstation opt into standalone local binaries.

## ADDED Requirements

### Requirement: Configure local tool reuse on the workstation

Dev1's managed user bazelrc SHALL set `LOCAL_TOOL_DIR` to the account's
existing local binary directory. The runner SHALL omit this setting.

#### Scenario: The workstation runs Bazel

- **WHEN** a checkout supports local binaries
- **THEN** Bazel receives the directory where the development role installs AL
