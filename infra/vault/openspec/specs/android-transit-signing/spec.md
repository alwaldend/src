# android-transit-signing Specification

## Purpose

Vault gives the Android launcher and ActivityWatch ingester separate Transit
signing keys for their APK releases.

## Requirements

### Requirement: Isolate the APK signing identities

Vault SHALL give Android Launcher and ActivityWatch Ingester independent
access to their own Transit signing paths.

#### Scenario: Request an APK signature

- **WHEN** one Android release identity signs through Transit
- **THEN** the identity can use its application key
- **AND** the identity has no permission to use the other application's key
