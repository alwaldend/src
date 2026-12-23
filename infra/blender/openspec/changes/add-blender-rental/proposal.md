## Why

Rendering with the published Blender image currently requires manual host selection and rental management.

## What Changes

Move the image into the Blender component and add a Terraform lifecycle for one SSH-accessible GPU rental.

## Capabilities

### New Capabilities

- `blender-rental` selects a suitable offer and exposes SSH coordinates for headless rendering.

## Impact

Blender owns its image targets, Vault identity and state. Shared Vault and Vast.ai membership enable dedicated key delivery on rollout. Existing registry tags stay unchanged.
