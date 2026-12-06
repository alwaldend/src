## Why

The deployed llama image requires an exact portal name before its Supervisor launcher starts.

## What Changes

- The llama rental SHALL register its primary portal entry as Llama.cpp so the image supervisor starts the inference service.

## Capabilities

### New Capabilities

- `llama-portal-registration`

### Modified Capabilities

## Impact

The rendered Vast.ai startup configuration.
