## Why

MiniDroid boots on the Zenbook but lacks the framework and desktop apps.
The locked GrapheneOS release only defines the desktop product for x86-64.

## What Changes

- Build the shared desktop product for ARM64 and check its system and app payloads.
- Package a separate development USB image with the Zenbook kernel and measure boot progress.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `android-image` adds an ARM64 desktop and its in-memory boot path.

## Impact

The pinned Android checkout gains a local product definition. This adds a
large optional build without changing the existing USB targets, installing
to internal storage or fetching another upstream dependency.
