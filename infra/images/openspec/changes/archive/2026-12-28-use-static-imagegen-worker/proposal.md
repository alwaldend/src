## Why

The image generation worker needs access to both existing publishers.

## What Changes

Allow the worker package to use the common build-derived inventory and registry configurations.

## Capabilities

### New Capabilities

- `imagegen-publication`

## Impact

Changes the checked-in infra/images configuration and its consumers. Live rollout requires separate authorization.
