## Why

Automatic thread selection can exceed the CPU quota of a shared rental.

## What Changes

Allow the caller to set CPU threads and GPU expert cache size for one matching repository.

## Capabilities

### New Capabilities

- `vast-moe` tunes an existing CPU expert deployment.

### Modified Capabilities

None.

## Impact

Only callers passing tuning settings opt in. Changes restart the existing service.

Support a physical batch size for prompt processing.

Allow the caller to choose the server reasoning default and the host prompt cache limit per model.
