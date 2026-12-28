## Why

The evaluation controller needs to start later rentals after its initial Vault session expires and operate without a personal ComfyUI login.

## What Changes

Generate temporary web credentials and use the deployment's authentication command before allocation and during certificate issuance.

## Capabilities

### New Capabilities

### Modified Capabilities

- `image-generation-evaluations` keeps each rental independent of earlier credentials.

## Impact

Controller, evaluation CLI and loopback fixtures. No changes to the personal rental or Vault policy.
