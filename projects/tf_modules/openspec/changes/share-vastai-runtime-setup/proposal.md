## Why

ComfyUI, vLLM and llama.cpp share marketplace constraints. The application module and the direct llama.cpp rental each own their launch settings.

## What Changes

- Share marketplace selection in `vastai_offer` and keep the ComfyUI and Forge wrappers on `vastai_instance`.

## Capabilities

### New Capabilities

- `shared-vastai-runtime`

### Modified Capabilities

## Impact

Provision Vast.ai application rentals through a shared module.
