## Why

The move to `infra/comfyui` needs a working deployment and removal of the previous managed resources.

## What Changes

- Publish and verify the replacement release before decommissioning the old image repository. Keep destruction protection on all active repositories.

## Capabilities

### Modified Capabilities

- `dockerhub-repositories`: Retire the superseded worker repository.

## Impact

The rollout affects ComfyUI infrastructure and leaves other workers and shared services in place.
