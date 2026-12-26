## Why

One active request occupies the only slot on the rental. Two clients need to
work concurrently while retaining the current context budget for each request.

## What Changes

Configure two slots through the Vast runtime playbook and verify the active
slot count and per-slot context before accepting the restart.

## Capabilities

### New Capabilities

- `llama-parallel-slots` manages concurrency on the existing rental.

## Impact

The llama playbook and collection role change. Terraform bootstrap, the
rental identity and the Codex context budget stay unchanged.
