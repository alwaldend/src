## ADDED Requirements

### Requirement: Version and sign the app release

The app SHALL use the Bazel stable workspace version and its own signing
identity for the release APK.

#### Scenario: Build and sign a release

- **WHEN** a release build receives a publishable workspace version
- **THEN** the APK manifest reports that version and its derived release version code
- **AND** the app signing target uses the existing app signing key
