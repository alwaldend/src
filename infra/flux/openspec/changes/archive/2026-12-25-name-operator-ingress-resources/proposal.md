## Why

Fixed names collide between Operator ingress releases. Vault and the
Operator must follow the issuer, service account and CA ConfigMap names.

## What Changes

Use the shared Helm library for release identities and labels. Bind Vault
and the Operator to the same configured name.

## Capabilities

### Modified Capabilities

- `infra-flux` coordinates Operator ingress identities.

## Impact

The Flux AppRole and workload roots both change. The release replaces
the old resources without widening permissions.
