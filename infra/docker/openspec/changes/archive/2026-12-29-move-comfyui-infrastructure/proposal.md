## Why

The worker and its rental configuration are specific to ComfyUI. Naming the project after the runtime makes its ownership clear.

## What Changes

- Declare the ComfyUI repository for new worker releases and retain the protected historical repository.

## Capabilities

### Modified Capabilities

- `dockerhub-repositories`: Include the ComfyUI worker repository.

## Impact

The project moves directly to `infra/comfyui`. Infrastructure rollout and registry publication are separate operations.
