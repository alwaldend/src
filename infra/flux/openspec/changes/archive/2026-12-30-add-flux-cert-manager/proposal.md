## Why

Flux currently installs MetalLB but has no certificate controller or issuer for the operator.

## What Changes

Install cert-manager through Git sync, then reconcile the namespaced Vault issuer. Track the existing Vault API trust settings with the cluster CA.

## Capabilities

### Modified Capabilities

- `infra-flux` gains local certificate management for the operator.

## Impact

Install the API definitions, controllers, webhook and issuer RBAC. Retain the AppRole signing policy. Leave certificate requests and ingress separate.
