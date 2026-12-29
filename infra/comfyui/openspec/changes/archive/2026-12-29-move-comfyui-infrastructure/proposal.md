## Why

The worker and its rental configuration are specific to ComfyUI. Naming the project after the runtime makes its ownership clear.

## What Changes

- Move the rental, worker, evaluator and documentation to `infra/comfyui` with a dedicated ComfyUI identity and backend.

## Capabilities

### Modified Capabilities

- `imagegen-rental`: Use the ComfyUI path, AppRole and dedicated backend.
- `shared-vastai-runtime`: Use the same worker release for both rental paths under the new owner.

## Impact

The project moves directly to `infra/comfyui`. Infrastructure rollout and registry publication are separate operations.
