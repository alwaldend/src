## Why

Android release runners need remote signatures for each existing app key.

## What Changes

- Enable the shared Transit signing policy for both Android app identities.

## Capabilities

### New Capabilities

- `android-transit-signing`: Independent permissions for Android release signatures.

### Modified Capabilities

None.

## Impact

The two app AppRoles in the main Vault Terraform root.
