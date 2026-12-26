## Why

Both managed hosts read objects directly. The unused mount role still
bundles the rclone executable into every Ansible deployment.

## What Changes

Remove the mount role, its fixture and its Bazel visibility grant.
The direct download extension continues to own the pinned client.

## Capabilities

### Removed Capabilities

- `rclone` provided persistent read-only mounts in add-rclone-role.

## Impact

No deployment imports the role. Both hosts have retired their mounts.
