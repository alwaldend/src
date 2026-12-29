## Why

An executable's owner may have read access while the developer does not.

## What Changes

Use the installer's read access when signaling replacement of a damaged helper.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` covers cache repair regardless of file ownership.

## Impact

Local binary installer and offline tests. No host configuration changes.
