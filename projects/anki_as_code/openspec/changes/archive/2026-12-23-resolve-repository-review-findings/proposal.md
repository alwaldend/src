## Why

- Retrying a partial Anki apply can create duplicate notes
- Stabilize WASM worker startup and shutdown

## What Changes

- Remove unbound additions after failed execution and check partial native failure behavior.
- Separate close and worker shutdown deadlines for the WASM workflows.

## Impact

Validate the affected entry points in projects/anki_as_code with local checks.
