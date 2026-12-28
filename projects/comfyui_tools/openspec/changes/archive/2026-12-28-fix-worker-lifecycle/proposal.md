## Why

The evaluator hashes a complete defaults file even though only the resolved settings reach a worker.

## What Changes

- Use the selected installation for runtime compatibility and remove the extra runtime input.

## Capabilities

### Modified Capabilities

- `image-generation-evaluations` covers resolved worker compatibility.

## Impact

The change is local to `projects/comfyui_tools` and its callers. Verification is offline.
