## Why

The worker implements archive downloads, interpreter selection and file filtering in a private Starlark rule.

## What Changes

- Use standard archive, Python and packaging targets while preserving the node pins, evaluator inputs, profile isolation and runtime files.

## Capabilities

No behavioral changes.

## Impact

The existing image, worker and evaluator targets verify the migration.
