## Why

An F-Droid client needs a signed repository index to discover and verify releases served by the download host.

## What Changes

- Add the F-Droid signing AppRole and a command to initialize its repository key in Vault.
- Add a command to generate and sign an index from release APKs on the publishing machine.

- Track repository configuration and the Hugo app catalog in source control.
- Regenerate the signed client index from the selected apps for each deployment.

## Capabilities

### New Capabilities

- `fdroid-repository-signing`: Initialize and reuse a repository signing identity through Vault.

### Modified Capabilities

None.

## Impact

The F-Droid component owns repository signing, the Bazel app inventory, and
the app catalog source. Public serving and APK release signing have independent lifecycles.
