# local-tool-directory Specification

## Purpose

Let the managed development workstation opt into standalone local binaries.

## Requirements

### Requirement: Configure local tool reuse on the workstation

Dev1's managed user bazelrc SHALL set `LOCAL_TOOL_DIR` to the absolute path
of `~/.cache/alwaldend/tools`. The runner SHALL omit this setting.

#### Scenario: The workstation runs Bazel

- **WHEN** a checkout supports local binaries
- **THEN** Bazel receives the user cache directory independently of the shell installation
