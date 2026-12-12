## Why

- Bound cold worker handshakes and preserve stream failure causes

## What Changes

- Allow cold compilation during the handshake and retain the original stream error.

## Impact

Validate the affected entry points in projects/anki_grpc with local checks.
