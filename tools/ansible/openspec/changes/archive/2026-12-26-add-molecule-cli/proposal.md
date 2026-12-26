## Why

Provide an executable Molecule CLI for developing and running Ansible scenarios
with the repository's pinned Ansible toolchain.

## What Changes

- Lock Molecule with the existing Ansible Python dependencies.
- Expose `//tools/ansible:molecule` with the packaged Ansible commands on `PATH`.

## Capabilities

### New Capabilities

- `molecule-cli`: A Bazel-managed Molecule entry point.

### Modified Capabilities

None.

## Impact

The CLI, dependency lock, and documentation live in `tools/ansible`. Guest
provisioning and collection scenarios are tracked by the separate
[QEMU runner change](../../../../../molecule/openspec/changes/add-qemu-molecule-runner/proposal.md).
