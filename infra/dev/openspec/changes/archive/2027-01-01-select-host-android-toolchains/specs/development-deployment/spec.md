## ADDED Requirements

### Requirement: Enable native Android builds on managed hosts

The managed workstation and runner accounts SHALL select the Android NDK toolchains in this workspace.

#### Scenario: Use the repository checkout

- **WHEN** either account builds a native ARM64 Android target in the root workspace
- **THEN** Bazel selects the compiler from the account's configured NDK

#### Scenario: Use a workspace without Android support

- **WHEN** the workspace omits the Android toolchain configuration
- **THEN** the managed account does not add an unresolved NDK toolchain label
