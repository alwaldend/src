## Why

The DC1 Traefik guest is being retired. The old Flux cluster is already offline.

## What Changes

Document the remaining public route and discovery identity for the next install.

## Capabilities

### Modified Capabilities

- `infra-flux` uses public ingress from both DNS views.

## Impact

Clients in DC1 will need a client certificate for the Operator when deployed.
The backend NodePort and Vault OIDC callback stay unchanged.
