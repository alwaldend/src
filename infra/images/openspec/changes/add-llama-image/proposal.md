## Why

A Vast rental should boot the selected server and UI without a second installation over SSH.

## What Changes

Expose the shared Ubuntu base and both Images publishers to the llama.cpp image in `infra/llama/image`.

## Capabilities

### New Capabilities

- `llama-image` packages the Vast runtime.

## Impact

The rental selects its model at boot. Model weights and credentials stay outside the image.
