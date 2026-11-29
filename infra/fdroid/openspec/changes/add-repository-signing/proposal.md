## Why

An F-Droid client needs a signed repository index to discover and verify releases served by the download host.

## What Changes

- Add the F-Droid signing AppRole and a command to initialize its repository key in Vault.
- Add a command to generate and sign an index from release APKs on the publishing machine.

- Keep the public client index and Hugo app catalog in source control.

## Capabilities

### New Capabilities

- `fdroid-repository-signing`: Initialize and reuse a repository signing identity through Vault.

### Modified Capabilities

None.

## Impact

The F-Droid component owns signing. It also owns the source-controlled client index and the app catalog source. Public serving and APK release signing have independent lifecycles.
