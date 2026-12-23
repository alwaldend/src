## Why

Use a compatible device GPU for local inference and make the active
backend visible in completed results.

## What Changes

Try GPU initialization first, fall back to CPU on failure and include the
backend in the editor statistics.

## Capabilities

### Modified Capabilities

- `android-launcher` selects a backend for each loaded engine.

## Impact

Shared Android inference, optional device library access and statistics.
