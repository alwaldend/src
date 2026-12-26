## Why

Before building a desktop image we need to see the Android build rules selected for x86-64.

## What Changes

Add a manual GrapheneBook graph target and check that its combined Ninja file includes the Soong and Make rules.

## Capabilities

### New Capabilities

- `android-graph` generates the Android product graph without building the image.

## Impact

Explicit runs require a locked source checkout and Linux host tools.
