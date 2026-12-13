## ADDED Requirements

### Requirement: Preserve build outputs at session end

The repository SHALL leave Bazel cleanup independent of the Codex session lifecycle.

#### Scenario: End a session in a built worktree

- **WHEN** a Codex session ends in a linked worktree with Bazel outputs
- **THEN** the project configuration does not schedule Bazel cleanup
