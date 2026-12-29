## Why

Bazel helpers do not need to be on the shell search path.

## What Changes

Set dev1's managed LOCAL_TOOL_DIR to the account's .cache/alwaldend/tools directory. Keep the runner unchanged.

## Capabilities

### Modified Capabilities

- `local-tool-directory` separates the cache from shell commands.

## Impact

Dev1 desired state only. No deployment.
