## Why

The move to `infra/comfyui` needs a working deployment and removal of the previous managed resources.

## What Changes

- Create the ComfyUI role and issuance policy, then retire only the previous component identity and its dedicated policies.
- Move the two operator-managed model credentials to ComfyUI before deleting their old copies.

## Capabilities

The existing contract applies to the new component.

## Impact

The rollout affects ComfyUI infrastructure and leaves other workers and shared services in place.
