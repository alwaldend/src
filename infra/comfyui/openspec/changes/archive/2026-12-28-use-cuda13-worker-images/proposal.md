## Why

The existing CUDA 12.8 runtime accounts for most of the download.

## What Changes

- Keep the ComfyUI and PyTorch versions, pin their CUDA 13.0 builds and publish the next worker revision. Retire the superseded tag after checking the new release.

## Capabilities

### Modified Capabilities

- `imagegen-rental` — Run ComfyUI with CUDA 13.

## Impact

Pin matching CPython 3.12 wheels using the Torch distribution metadata. Use the shared worker packaging default. Keep the model downloads and secret delivery unchanged.
