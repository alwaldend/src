# android-build Specification

## Purpose

Android build guidance reserves the parallel Gradle build requirement for
submissions to the official F-Droid repository.

## Requirements

### Requirement: Select Android build tooling by distribution destination

The Android skill SHALL require a parallel Gradle build only for submissions
to the official F-Droid repository.

#### Scenario: Local or Alwaldend distribution

- **WHEN** an app is built locally or for the Alwaldend F-Droid repository
- **THEN** the skill allows a Bazel-only project

#### Scenario: Official F-Droid submission

- **WHEN** preparing a submission to the official F-Droid repository
- **THEN** the skill describes the parallel Gradle build and its dependency verification

### Requirement: Optional Android NDK toolchains

The root workspace SHALL allow native Android toolchain selection through the named `al_android` build configuration.

#### Scenario: Build without an Android installation

- **WHEN** a host with no SDK or NDK builds the installer or GrapheneBook packaging utilities
- **THEN** the build succeeds without loading the local NDK repository

#### Scenario: Request a native Android build

- **WHEN** an operator supplies the installed NDK and selects its toolchains on the command line
- **THEN** Bazel resolves the ARM64 Android C++ toolchain
