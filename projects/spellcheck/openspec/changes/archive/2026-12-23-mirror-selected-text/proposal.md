## Why

Users need to review and copy a result and invoke Spellcheck from selected text.

## What Changes

Show a read-only mirror, add two Android selection actions and refine the launcher mark.

## Capabilities

### Modified Capabilities

- `android-launcher` accepts selected text and exposes the current pass-through result.

## Impact

Only the Android app and its tests change. No inference or network access is added.
