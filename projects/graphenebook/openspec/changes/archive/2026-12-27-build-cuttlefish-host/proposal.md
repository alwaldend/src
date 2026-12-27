## Why

The GrapheneBook desktop images need compatible Cuttlefish host tools.
The pinned checkout already defines the matching archive.

## What Changes

- Build the Cuttlefish host package independently of the guest images.
- Check the extracted launcher, host tools and desktop configuration.

## Capabilities

### New Capabilities

- `cuttlefish-host` provides the host archive for the x86-64 desktop.

## Impact

GrapheneBook uses its existing Soong driver and Android lock. Building the
archive leaves host setup and guest launch to a separate step.
