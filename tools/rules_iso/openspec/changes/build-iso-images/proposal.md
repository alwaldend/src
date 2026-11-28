## Why

Give Bazel consumers a shared way to build an ISO from declared files.

## What Changes

- Add a workspace rule with explicit file names, volume ID, and output.
- Use the rule to build the Molecule cloud-init seed.

## Capabilities

### New Capabilities

- `iso-image-build`: Deterministic ISO image creation from declared root files.

### Modified Capabilities

None.

## Impact

The rule uses the repository's pinned PyCdlib toolchain. The Molecule target
supplies cloud-init inputs through its existing template workflow.
