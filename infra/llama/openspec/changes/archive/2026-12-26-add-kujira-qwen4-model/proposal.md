## Why

Operators need a repository-maintained way to select Kujira's Qwen4 35B A3B
GGUF for the llama.cpp rental.

## What Changes

- Add a checked-in deployment configuration with named llama.cpp model profiles
  that declare the Hugging Face repository and optional quantization separately.
- Add Kujira's `UD-Q4_K_M` quantization as a selectable model profile.

## Capabilities

### New Capabilities

- `llama-model-selection` provides named model profiles for the rental.

### Modified Capabilities

None.

## Impact

The rental Terraform package reads the deployment configuration. The Vast image
downloads the selected GGUF on first boot through its native loader.
