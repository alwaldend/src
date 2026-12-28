## Why

Installing ComfyUI assets over SSH splits the rental across two deployment systems.

## What Changes

Build one pinned OCI worker. Select its model at rental creation, keep authenticated access and remove the playbook.

## Capabilities

### Modified Capabilities

- `imagegen-rental`
- `shared-vastai-runtime`
- `krea-2-profile`
- `minimax-h3-video-profile`
- `moss-image-profile`
- `moss-image-heal-profile`

## Impact

Changes the checked-in infra/image_gen configuration and its consumers. Live rollout requires separate authorization.
