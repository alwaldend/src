## Why

A project cannot exclude manifest resolution from wildcard builds while
the Repo macro emits untagged helper targets.

## What Changes

Allow the caller to tag the lock, updater and freshness checks together.

## Capabilities

### Modified Capabilities

- `manifest-checkout` covers wildcard selection for lock targets.

## Impact

Callers that omit tags keep their current selection behavior.
