## Why

Development and CI hosts need the same read-only rclone mount lifecycle.
Keeping the installer and systemd logic in a playbook prevents reuse.

## What Changes

- Package the pinned Linux x86-64 client in the collection.
- Provide a reusable role for persistent read-only mounts with encrypted credentials.

## Capabilities

### New Capabilities

- `rclone` manages the host service for a caller-selected remote and account.

## Impact

Callers own the remote, configuration source, mount path and service ordering.
The role does not grant access or deploy to a host.
