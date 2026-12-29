## Why

The first version exposed a different generated macro for each tool and
required module declarations to name private implementation targets.
Review the complete integration and give BUILD authors one interface.

## What Changes

Use `tools/local_tools` and `local_tools_binary`. Keep source targets private,
require an explicit host directory and limit installed generators to opted-in data.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` gains a common declaration for local binaries.

## Impact

Root Bazel integration, AL and certificate login. No deployment.
