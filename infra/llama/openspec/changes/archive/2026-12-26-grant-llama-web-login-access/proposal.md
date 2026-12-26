## Why

Vault administrators need read access to the llama web login to sign in to the writing service.

## What Changes

- Grant members of `global_admins` read access to the llama web login and its version metadata.

## Capabilities

### New Capabilities

- `llama-web-login-access`

### Modified Capabilities

## Impact

The llama AppRole Terraform root manages the additional Vault policy and identity group.
