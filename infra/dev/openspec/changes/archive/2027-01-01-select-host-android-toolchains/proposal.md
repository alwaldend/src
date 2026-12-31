## Why

Development and runner accounts build native Android code alongside other projects.

## What Changes

Select the Android compiler on managed hosts in workspaces that provide the Android configuration.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `development-deployment` selects native tools on the two managed accounts.

## Impact

A global toolchain label would escape into unrelated workspaces. Enable the named profile on each host and let the root workspace supply its own toolchain label.
