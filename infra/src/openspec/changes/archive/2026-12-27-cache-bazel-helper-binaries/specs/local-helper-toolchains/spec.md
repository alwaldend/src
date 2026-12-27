## ADDED Requirements

### Requirement: Separate cached binaries from shell commands

Local tool installers SHALL default to `~/.cache/alwaldend/tools` and preserve
the standalone shell installation of AL.

#### Scenario: Refresh a cached tool

- **WHEN** a developer refreshes a Bazel helper
- **THEN** only the requested standalone binary in the cache is replaced
- **AND** the existing shell command in `~/.local/bin` remains unchanged
