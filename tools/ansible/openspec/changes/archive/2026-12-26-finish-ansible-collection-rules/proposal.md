## Why

Playbook packages and roles have Bazel helpers, but each collection author
must assemble the namespace and runtime trees by hand.

## What Changes

- Package a named collection from Galaxy metadata and mapped sources.
- Combine local collections with the lock extension's runtime tree.

## Capabilities

### New Capabilities

- `collection-packaging` covers collection names, source paths and runtime layout.

### Modified Capabilities

None.

## Impact

The rules live in `tools/ansible` and serve `al_ansible_binary` consumers.
