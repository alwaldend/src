## Why

Direct commands still compile shared helpers across worktrees.

## What Changes

Refresh all registered helpers together and let shared AL command wrappers use cached plugins. Preserve typed source targets, CLI arguments and offline validation.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` covers reuse by shared developer commands.

## Impact

Root build integration, local installers, AL wrappers and documentation.
