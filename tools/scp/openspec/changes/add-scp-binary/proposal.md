## Why

Bazel callers need SCP to use the same AL credential lifecycle as SSH.

## What Changes

- Expose the SCP macro and runnable target in `tools/scp`.

## Capabilities

### New Capabilities

- `scp-binary` provides an AL-wrapped host SCP client.

### Modified Capabilities

## Impact

Bazel callers can use SCP with their existing AL configuration.
