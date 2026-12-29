## Why

The worker and its rental configuration are specific to ComfyUI. Naming the project after the runtime makes its ownership clear.

## What Changes

- Allow the ComfyUI package to consume shared worker layers and publish its release under the new name.

## Capabilities

Existing behavior follows the project to its new path.

## Impact

The project moves directly to `infra/comfyui`. Infrastructure rollout and registry publication are separate operations.
