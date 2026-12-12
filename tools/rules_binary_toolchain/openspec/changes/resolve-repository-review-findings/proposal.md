## Why

- Toolchain preparation ignores failed subprocesses

## What Changes

- Check command status before exposing a toolchain and include Go CLI dependencies in the release manifest.

## Impact

Validate the affected entry points in tools/rules_binary_toolchain with local checks.
