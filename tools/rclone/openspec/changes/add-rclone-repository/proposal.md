## Why

Bazel consumers need checksum-pinned files from an existing mount and a
way to publish build outputs only when explicitly requested.

## What Changes

- Declare remote files in Bzlmod and optional uploads in the consuming BUILD package.
- Read through Bazel's downloader and use the existing rclone client for uploads.
- Verify downloaded bytes and keep writes behind explicit runnable targets.

## Capabilities

### New Capabilities

- `rclone-repository` covers mounted inputs and package-owned upload targets.

## Impact

The host owns the mount. AL injects upload configuration and writer credentials
through the publishing project's Vault AppRole. This change grants no additional access.
