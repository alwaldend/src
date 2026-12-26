## Why

Local worktrees and CI builds need the same stable path for repository
inputs without receiving object storage credentials.

## What Changes

- Mount the repository bucket read-only at `/srv/repo-bucket` on dev1 and secure1.
- Use the deployment identity to provision an encrypted systemd credential.
- Restrict mounted reads to the host's build account and root.

## Capabilities

### New Capabilities

- `repo-bucket-mount` covers persistent development and CI reads.

## Impact

Both host plays use one service definition. No job or workstation needs
to start a mount per build. No deployment is included.
