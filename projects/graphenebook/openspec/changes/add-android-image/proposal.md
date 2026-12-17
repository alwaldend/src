## Why

GrapheneBook needs a way to build the generic Android system image after inspecting the product graph.

## What Changes

Add a manual image target and a smoke test for the system and verified boot metadata images.

## Capabilities

### New Capabilities

- `android-image` builds the x86-64 Generic System Image and its verified boot metadata.

## Impact

Explicit runs require the full locked checkout and Linux x86-64 host tools.
