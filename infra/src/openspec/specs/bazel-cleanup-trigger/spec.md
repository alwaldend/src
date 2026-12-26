# bazel-cleanup-trigger Specification

## Purpose

Bazel build outputs remain available for reuse when a Codex session ends.

See [`tools/bazelrc/README.md`](../../../../../tools/bazelrc/README.md).

## Requirements

### Requirement: Preserve build outputs at session end

The repository SHALL leave Bazel cleanup independent of the Codex session lifecycle.

#### Scenario: End a session in a built worktree

- **WHEN** a Codex session ends in a linked worktree with Bazel outputs
- **THEN** the project configuration does not schedule Bazel cleanup
