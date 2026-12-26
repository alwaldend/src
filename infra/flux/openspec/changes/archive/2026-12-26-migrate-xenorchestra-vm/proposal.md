## Why

The shared Xen Orchestra module centralizes VM defaults and memory bounds.

## What Changes

Keep both Talos guests at 4 GiB fixed. Preserve the seed lifecycle and only rebootstrap on control-plane replacement.

## Capabilities

Retain existing behavior while adopting the module.

## Impact

Source migration only. Publish after the shared module lands on master.
