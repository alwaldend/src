## Why

Android can stop the spinner when users disable animations. A still icon
makes it hard to tell whether a check is running.

## What Changes

Show a visible checking label when animations are disabled.

## Capabilities

### Modified Capabilities

- `android-launcher` shows progress with or without motion.

## Impact

Android editor, selection dialog and inference smoke test.
