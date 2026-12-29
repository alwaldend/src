## Why

The worker and its rental configuration are specific to ComfyUI. Naming the project after the runtime makes its ownership clear.

## What Changes

- Declare the ComfyUI AppRole, web lifecycle policy and certificate role under the new component name.

## Capabilities

Existing behavior follows the project to its new path.

## Impact

The project moves directly to `infra/comfyui`. Infrastructure rollout and registry publication are separate operations.
