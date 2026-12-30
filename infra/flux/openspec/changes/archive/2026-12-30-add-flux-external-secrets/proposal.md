## Why

Flux Operator requires confidential OIDC client credentials for browser login.

## What Changes

Reconcile External Secrets and a Vault-backed web configuration in separate stages. Bind one service account to the existing OIDC client read policy.

## Capabilities

### Modified Capabilities

- `infra-flux` gains External Secrets support.

## Impact

The AppRole root owns the new Vault role. UI activation and ingress stay separate.
