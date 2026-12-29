## Why

The static worker and evaluator still depend on a file in the obsolete ComfyUI
Terraform wrapper. Removing the wrapper would break both builds.

## What Changes

- Give image_gen its own runtime defaults for the worker and evaluator.
- Keep the offer selector and the existing Terraform state migration.

## Capabilities

The runtime contract stays the same.

## Impact

Only the image_gen build inputs change. The legacy modules remain available.
