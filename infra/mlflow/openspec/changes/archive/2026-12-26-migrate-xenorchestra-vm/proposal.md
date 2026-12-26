## Why

The shared Xen Orchestra module centralizes VM defaults and memory bounds.

## What Changes

Keep 4 GiB fixed. The highest hourly average reached 2934 MiB. Preserve disk order from storage.json.

## Capabilities

Retain existing behavior while adopting the module.

## Impact

Source migration only. Publish after the shared module lands on master.
