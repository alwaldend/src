## Why

The ComfyUI image needs to retain its current layers as packaging moves to `tools/oci`.

## What Changes

- Use `oci_layer` with default Zstandard compression for the worker file layers.

## Capabilities

Existing image behavior is unchanged.

## Impact

Compare the image manifest and publisher inventory before and after the migration.
