## Why

An F-Droid client needs a signed repository index to discover and verify releases served by the download host.

## What Changes

- Give the F-Droid AppRole access to the public certificate and the Vault Transit signing endpoint.
- Generate indexes from release APKs and sign them with the existing repository identity through Transit.

- Track repository configuration and the Hugo app catalog in source control.
- Regenerate the signed client index from the selected apps for each deployment.

## Capabilities

### New Capabilities

- `fdroid-repository-signing`: Preserve the repository certificate and sign indexes through Vault Transit.

### Modified Capabilities

None.

## Impact

The F-Droid component owns repository signing, the Bazel app inventory, and
the app catalog source. Public serving and APK release signing have independent lifecycles.
