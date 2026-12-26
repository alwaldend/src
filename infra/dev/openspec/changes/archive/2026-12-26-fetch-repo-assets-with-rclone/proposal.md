## Why

The tools/rclone extension needs direct read access on dev1 and secure1.

## What Changes

Replace mount-repo-bucket with a Vault-backed rclone config for the build account.

## Capabilities

### New Capabilities

- `repo-bucket-reader` covers direct reads on managed hosts.

## Impact

All processes under the build account can reuse the reader key.
