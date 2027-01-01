## Why

An unconditional NDK registration prevents fresh hosts from building
the installer. A host import also depends on a particular checkout layout.

## What Changes

Let the root workspace extend a named Android configuration on machines
that request it. Leave shared presets and unrelated workspaces alone.

## Capabilities

### New Capabilities

- `android-build-config` selects native Android toolchains in the root workspace.

## Impact

Check native compilation with the profile and bootstrap without it.
