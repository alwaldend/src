## Why

Bazel helpers do not need to be on the shell search path.

## What Changes

Put the Bazel helper binaries in ~/.cache/alwaldend/tools. Preserve the existing standalone AL shell installation.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` separates the cache from shell commands.

## Impact

Root Bazel helper installers, configuration and documentation.
