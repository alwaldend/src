## Why

Rendering a composition in the checkout leaves a history identifier and video state beside its source files. A clean render should require no Git exclusions.

## What Changes

Add a Bazel action for HyperFrames videos with declared composition inputs, a private working copy and one declared video output. Retain the interactive CLI for editing.

## Capabilities

- `hyperframes-render` covers source isolation and video output.

## Impact

The action reuses the pinned HyperFrames CLI and Chrome Headless Shell. Local builds require FFmpeg and FFprobe.
