## Why

The shared public origin replaces the dedicated DC1 website guest.

## What Changes

Remove the scoped XCP-ng deployment and its publisher after retiring the
guest. Keep the two detached disks and the shared Xen Orchestra tooling.

## Capabilities

### New Capabilities

- `website-nanos-vm` describes retirement of the local deployment.

## Impact

DC1 uses public website DNS. No staging, Download or shared storage
resources are removed.
