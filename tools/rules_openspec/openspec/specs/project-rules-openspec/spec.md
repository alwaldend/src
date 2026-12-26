# project-rules-openspec Specification

## Purpose

Define reusable Bazel validation and execution behavior for owner-local OpenSpec workspaces.

## Requirements

### Requirement: OpenSpec validation

The system SHALL validate one owner-local OpenSpec workspace in a sandbox using the pinned OpenSpec CLI.

#### Scenario: current validation

- **WHEN** a caller runs the validation target
- **THEN** OpenSpec validates current specifications and active changes with strict mode

#### Scenario: archived validation

- **WHEN** a caller requests archived validation
- **THEN** the archive check verifies that archived task lists are complete

### Requirement: Generate workspace targets with Gazelle

The OpenSpec Gazelle extension SHALL generate a workspace source target and an owner-local validation target for a directory named `openspec` that contains `config.yaml`.

#### Scenario: Generate a workspace package

- **WHEN** Gazelle visits an owner-local OpenSpec workspace
- **THEN** its BUILD file declares a source target for the configuration, specs, and change artifacts
- **AND** the validation target runs strict current and archive checks against that source

#### Scenario: Regenerate an existing package

- **WHEN** Gazelle revisits a workspace with generated targets and manual attributes
- **THEN** it preserves the manual attributes and unrelated rules
- **AND** another run with the same inputs leaves the BUILD file unchanged

### Requirement: Owner-local work listing

The repository launcher SHALL list active change directories for the selected owner, show checked and remaining tasks, and point to local records for resumption. It SHALL report acceptance as unverified.

#### Scenario: Resume an owner with mixed progress

- **WHEN** an agent lists work in an owner workspace containing unfinished tasks, fully checked tasks, an empty change and an archive
- **THEN** the listing distinguishes the three active task states, omits archived changes and identifies available acceptance or validation records without inferring their verdict

#### Scenario: Existing callers

- **WHEN** an agent uses an upstream command such as `list --json`
- **THEN** the pinned CLI handles the original arguments and output
