## Why

The generic x86-64 system boots into init but has no matching vendor policy.
The pinned Android tree provides a Cuttlefish desktop product with its own
ramdisks, vendor policy and partition layout.

## What Changes

- Expose an independent desktop image target alongside the GSI.
- Check the desktop build graph for the expected images and vendor inputs
  before compiling the product.

## Capabilities

### Modified Capabilities

- `android-image` gains a Cuttlefish desktop image set.
- `android-graph` gains a desktop product graph and inspection test.

## Impact

Only GrapheneBook consumes these new manual targets. They use the existing
source lock and Soong tooling.
