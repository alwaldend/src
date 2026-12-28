## Why

Replicated GPU code compresses poorly in the existing gzip layers.

## What Changes

- Add shared worker layer packaging with the existing Zstandard toolchain. Preserve base layers and explicit compression choices.

## Capabilities

### Modified Capabilities

- `oci-image-publication` — Compress worker layers by default.

## Impact

Use the compressor already pinned for OCI builds with a long matching window. Keep previously published release definitions stable.
