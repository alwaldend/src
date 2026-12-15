## Why

Operators need repeatable configuration and content publication without
rebuilding the guest or risking a partial release.

## What Changes

- Use the repository's rclone to publish one config document or one rendered site.
- Upload a fresh release before updating that hostname's pointer.

## Capabilities

### New Capabilities

- `static-site-publication` covers single-object config updates and per-host releases.

### Modified Capabilities

None.

## Impact

The tool accepts bucket names, configuration and a prepared directory.
The hosting project supplies the rclone remote and owns live deployment.
