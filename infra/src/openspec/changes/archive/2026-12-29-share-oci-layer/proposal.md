## Why

Worker-specific packaging makes the existing Zstandard default hard to reuse for other OCI images.

## What Changes

- Expose `oci_layer` from `tools/oci` with Zstandard by default and explicit gzip and uncompressed modes.

## Capabilities

### New Capabilities

- `oci-layer` provides the shared compression choices.

## Impact

Verify the compression modes and archive contents, then compare the three OCI digests.
