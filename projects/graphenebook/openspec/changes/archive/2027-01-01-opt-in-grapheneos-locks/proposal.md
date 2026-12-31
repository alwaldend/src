## Why

Wildcard builds skip the Android images but still contact the platform
and kernel manifest remotes.

## What Changes

Require explicit selection of both lock families, including their tests.

## Capabilities

### Modified Capabilities

- `source-lock` covers when Bazel can resolve GrapheneOS manifests.

## Impact

Refresh and test the locks by name when changing either manifest.
