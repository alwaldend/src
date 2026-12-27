## Why

GrapheneBook developers need the Cuttlefish CLI alongside the guest and host builds.

## What Changes

Expose the pinned client and check its command dispatch independently of Android.

## Capabilities

### Modified Capabilities

- `cuttlefish-host` gains a separate client target.

## Impact

The client can report its version and commands before the machine is
configured to run a virtual device.
