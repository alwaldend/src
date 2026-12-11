## Why

Make Qwen-Image-2.1 available through the managed image-generation installer.

## What Changes

- Register the model and its workflow and App pairs as an opt-in profile.
- Document model selection and the download footprint.

## Capabilities

### New Capabilities

- `qwen-image-2-1-profile` — Install Qwen-Image-2.1 through the managed profile selector.

## Impact

The existing Ansible installer consumes the shared ComfyUI model catalog.
