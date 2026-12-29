## Why

The image generation worker needs a Docker Hub destination.

## What Changes

Declare the image generation repository alongside the other GPU workers.

## Capabilities

### Modified Capabilities

- `dockerhub-repositories`

## Impact

Changes the checked-in infra/docker configuration and its consumers. Live rollout requires separate authorization.
