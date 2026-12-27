## Why

Make local binary reuse an explicit workstation choice.

## What Changes

Set one local tool directory in the managed workstation bazelrc.

## Capabilities

### New Capabilities

- `local-tool-directory` configures a trusted location for development tools.

## Impact

Dev1 desired state only. The runner and live hosts are unchanged.
