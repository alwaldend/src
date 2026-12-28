## Why

An unconditional marketplace lookup makes maintenance depend on a second available GPU.

## What Changes

- Let instance callers request the existing query without performing the search in the module.

## Capabilities

### Modified Capabilities

- `vastai-offer-order` covers deferred offer search.

## Impact

The change is local to `projects/tf_modules` and its callers. Verification is offline.
