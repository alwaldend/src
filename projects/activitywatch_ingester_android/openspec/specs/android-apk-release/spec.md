# android-apk-release Specification

## Purpose

ActivityWatch Ingester stamps and signs its own Android releases and gives
nightly builds a separate application ID.

## Requirements

### Requirement: Version and sign the app release

The app SHALL use the Bazel stable workspace version and its own signing
identity for the release APK.

#### Scenario: Build and sign a release

- **WHEN** a release build receives a publishable workspace version
- **THEN** the APK manifest reports that version and its derived release version code
- **AND** the app signing target uses the existing app certificate and signs through Vault Transit

#### Scenario: Install a nightly and weekly build side by side

- **WHEN** the workspace version identifies a nightly
- **THEN** its APK SHALL use the release application ID with a `.nightly` suffix
- **AND** its activity and service SHALL resolve to the compiled ingester classes
