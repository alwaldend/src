## Why

Bazel already knows each immutable object key. Reading through FUSE delays
visibility of new keys and requires a persistent mount.

## What Changes

Replace mounted reads from add-rclone-repository with a lazy rclone extension.
Migrate asset pins and print checkout-relative paths and SRI values after uploads.
Move the 79 existing assets to version directories and retire their old keys.

## Capabilities

### New Capabilities

- `rclone-fetch` covers verified, cached repository downloads.

## Impact

Keep consumer labels, hashes and project writers. The matching change in
infra/dev owns the host reader configuration.

Support groups of pinned files through one JSON manifest alongside
individual file declarations.
