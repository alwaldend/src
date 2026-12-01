## Why

Hand-editing a toolchain version requires updating every selected platform
archive, URL and integrity value consistently. The Bazel extension already
owns the meaning of the file. The repository updater needs a callable owner
for this operation, and maintainers need to be able to run it independently.

## What Changes

Plan a repository-local CLI for inspecting a lock, reporting eligible binary
releases and applying an exact set of toolchain updates. Pilot the shfmt lock.

## Capabilities

### New Capabilities

- `binary-toolchain-lock-cli` covers inspection and exact, verified lock updates.

### Modified Capabilities

None.

## Impact

The intended executable belongs to the binary ruleset. This change contains
planning documents. The separately released Bazel module retains its existing
build interface and dependencies.
