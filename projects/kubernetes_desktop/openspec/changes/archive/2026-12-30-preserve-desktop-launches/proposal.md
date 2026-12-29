## Why

Rebuilding the image cache can strand the running guest on a missing
Firefox digest. Closing and immediately reopening Firefox can also lose
an activation while Kubernetes still reports the old Job as running.

## What Changes

- Retain image content for the lifetime of the connected guest.
- Recheck conflicting launches during shutdown and test delayed exit reports.

## Capabilities

- Modify `desktop-images` to preserve deployed digests across builds.
- Modify `desktop-apps` to handle immediate reactivation.

## Impact

The QEMU launcher, image staging, catalog helper and their tests change.
The desktop service account needs to list pods in its namespace to
confirm whether a browser container has exited.
