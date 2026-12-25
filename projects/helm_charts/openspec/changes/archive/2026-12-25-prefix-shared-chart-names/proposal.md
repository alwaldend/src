## Why

Shared chart names should remain independent of repository layout.

## What Changes

Prefix all first-party charts with alwaldend- and update the discovery dependency.

## Capabilities

### Modified Capabilities

- `helm-charts` defines shared chart names.

## Impact

Chart names change. Kubernetes resources and release identities stay unchanged.
