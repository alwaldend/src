## Why

The alwaldend organization needs a repeatable way to create Docker Hub repositories for image publishing.

## What Changes

Declare blender and base_ubuntu in `infra/docker/config.json`, isolate credentials in Vault and provide a preview before reconciliation.
Give image publishers a separate Vault group for reading the upload credential.

## Capabilities

### New Capabilities

- `dockerhub-repositories` manages explicitly declared organization repositories.

## Impact

A new infrastructure project uses the existing Vault bootstrap flow. Image publishing stays with its current owners.
