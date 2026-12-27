## Why

Bazel kept selecting source after an unreadable helper was reinstalled.

## What Changes

Check cache recovery on the same Bazel server and preserve special-file safety.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` recovers from damaged cache entries.

## Impact

Local binary lookup and tests. No host configuration changes.
