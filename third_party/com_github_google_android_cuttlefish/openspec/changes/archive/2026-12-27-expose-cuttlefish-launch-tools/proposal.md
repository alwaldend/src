## Why

The host archive includes a placeholder for Cuttlefish input. The client
needs its own companion programs when launching a device.

## What Changes

- Expose the launch helpers from the pinned base package.

## Capabilities

### Modified Capabilities

- `cuttlefish-cli` supplies the launch tools alongside the existing client.

## Impact

GrapheneBook can stage the tools without installing a package on the host.
