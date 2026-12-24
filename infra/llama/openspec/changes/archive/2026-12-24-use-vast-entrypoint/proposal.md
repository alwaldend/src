## Why

Vast SSH setup overrides the worker and can require network access.

## What Changes

The worker SHALL start image-provided SSH before model downloads in Entrypoint mode.

## Capabilities

### New Capabilities

- `rental-access` covers custom worker startup.

## Impact

Changes infra/llama for Vast.ai rentals. No deployment.
