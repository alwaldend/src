## Why

Bazel callers need rsync to use the same AL credential lifecycle as SSH.

## What Changes

- Expose the rsync macro and runnable target in `tools/rsync`.

## Capabilities

### New Capabilities

- `rsync-binary` provides an AL-wrapped host rsync client.

### Modified Capabilities

## Impact

Bazel callers can use rsync with their existing AL configuration.
