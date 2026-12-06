## ADDED Requirements

### Requirement: Provision Vast.ai application rentals through a shared module

The shared module SHALL support native ComfyUI and llama.cpp images while retaining the existing resource addresses and ComfyUI startup payload.

#### Scenario: Use the shared implementation

- **WHEN** a caller uses the shared setup
- **THEN** A llama.cpp runtime supplies LLAMA_MODEL and LLAMA_ARGS and can use SSH-only access. A migrated ComfyUI caller keeps its existing inputs and rental resource address.
