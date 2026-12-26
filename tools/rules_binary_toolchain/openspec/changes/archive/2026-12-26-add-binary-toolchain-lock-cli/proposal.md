## Why

Maintainers need to edit binary toolchain locks for any publisher. The ruleset
owns the format, including the relationship between a named toolchain and
the archives for each of its versions.

## What Changes

Provide a repository-local offline CLI for creating, validating, inspecting,
and editing locks. A caller can export an entire toolchain group and merge it
into another lock using the same JSON representation.

## Capabilities

### New Capabilities

- `binary-toolchain-lock-cli` covers offline lock management.

### Modified Capabilities

None.

## Impact

Maintainers and repository automation can use the same commands. The
existing lock format and Bazel registration interface continue to apply.
