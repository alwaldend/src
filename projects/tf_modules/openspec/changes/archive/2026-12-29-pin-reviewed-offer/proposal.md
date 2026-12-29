## Why

Volatile marketplace ordering can invalidate a reviewed plan when the instance reselects an offer during apply.

## What Changes

Use the existing offer data source at plan time. Allow a caller with a retained contract to tolerate an empty marketplace.

## Capabilities

### Modified Capabilities

- `vastai-offer-order` provides a stable offer ID and an optional empty result.

## Impact

ComfyUI opts in. Existing callers continue to require offers.
