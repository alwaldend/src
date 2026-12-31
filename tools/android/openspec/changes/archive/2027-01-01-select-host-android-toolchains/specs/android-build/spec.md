## ADDED Requirements

### Requirement: Optional Android NDK toolchains

The root workspace SHALL allow native Android toolchain selection through the named `al_android` build configuration.

#### Scenario: Build without an Android installation

- **WHEN** a host with no SDK or NDK builds the installer or GrapheneBook packaging utilities
- **THEN** the build succeeds without loading the local NDK repository

#### Scenario: Request a native Android build

- **WHEN** an operator supplies the installed NDK and selects its toolchains on the command line
- **THEN** Bazel resolves the ARM64 Android C++ toolchain
