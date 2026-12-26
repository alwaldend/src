## Why

Install Blender once in an image so each Vast.ai worker can render immediately over SSH.

## What Changes

Build a Linux AMD64 image on the shared Ubuntu base and provide an offline render command.

## Capabilities

### New Capabilities

- `blender-image` packages the existing Blender toolchain and its runtime libraries.

## Impact

The Images publisher owns the release. Rental and GPU driver management remain external.
