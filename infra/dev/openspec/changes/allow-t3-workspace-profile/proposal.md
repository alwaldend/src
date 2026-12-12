## Why

T3 Code sends a workspace write policy when starting Auto turns. Managed Codex requirements reject the corresponding built-in profile before the model runs.

## What Changes

Allow the built-in workspace profile alongside the existing profiles and describe the difference from the host default.

## Capabilities

### New Capabilities

- `codex-permissions` governs workspace profile selection on Dev1.

## Impact

The managed requirements apply to all Codex clients on Dev1. Deployment is separate.
