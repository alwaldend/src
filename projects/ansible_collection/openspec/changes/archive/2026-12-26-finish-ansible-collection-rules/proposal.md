## Why

The collection omits its declared README and advertises dependency versions
that differ from the installed Galaxy artifacts.

## What Changes

- Adopt the collection rules and preserve both public package labels.
- Reconcile Galaxy metadata with the existing lock and verify discovery offline.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-ansible-collection` covers the packaged metadata and its dependencies.

## Impact

The runtime keeps its existing pins. No role behavior or host configuration changes.
