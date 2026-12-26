## Why

The original image staging design restricted access and expired uploads
but omitted encryption at rest. The same oversight can affect other buckets.

## What Changes

Require encryption by default in the infrastructure skill and cover the
decision with a temporary storage example.

## Capabilities

### New Capabilities

- `bucket-encryption-guidance` covers default protection and exceptions.

### Modified Capabilities

None.

## Impact

The guidance applies across storage providers. Updating it makes no
changes to existing infrastructure.
