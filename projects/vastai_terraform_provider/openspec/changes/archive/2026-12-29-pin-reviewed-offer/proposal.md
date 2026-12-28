## Why

Terraform can ask the provider to plan a creation again after approval. Repeating a marketplace search can return a different offer and invalidate the approved plan.

## What Changes

Bind allocation to the offer selected during planning. Keep certificate retries independent of spare GPU capacity.

## Capabilities

### Modified Capabilities

- `instance-networking` keeps the selected offer stable through apply.

## Impact

The Vast.ai provider and its offline Terraform acceptance suite cover creation, retention and replacement.
