## Why

The Images AppRole needs to publish the relocated OCI mirrors.

## What Changes

Include the Images identity in Forgejo login and package writers.

## Capabilities

### New Capabilities

- `images-forgejo-access` — Include the Images identity in Forgejo login and package writers.

## Impact

The Vault and Forgejo roots require separate authorized deployment.
This change grants no live permissions.
