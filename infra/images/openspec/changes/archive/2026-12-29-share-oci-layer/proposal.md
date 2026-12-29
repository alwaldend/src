## Why

The compressor packages OCI layers for any image, so it belongs with the shared Bazel tools.

## What Changes

- Move the layer API to `tools/oci` and keep publishing and imported layers unchanged.

## Capabilities

Existing image behavior is unchanged.

## Impact

Check all active callers and verify unchanged publication inventories.
