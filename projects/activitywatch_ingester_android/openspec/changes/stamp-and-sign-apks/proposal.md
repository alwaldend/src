## Why

Release APKs need the repository version in their Android manifest and must
retain the app's existing signing identity.

## What Changes

- Use the stamped workspace version for release APKs.
- Own APK signing in the app project.

## Capabilities

### New Capabilities

- `android-apk-release`: Stamp and sign an app release.
