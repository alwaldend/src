## Why

DC1 browsers can reach the new MetalLB address directly using the same
Operator hostname and Vault login as public clients.

## What Changes

Split the Operator CNAME by DNS view. Route DC1 to cluster Traefik over
HTTPS with the Vault-issued certificate. Keep public client authentication.

## Capabilities

### Modified Capabilities

- `infra-flux` sends DC1 browsers to the private ingress.

## Impact

Only DC1 clients need to trust the internal server CA for this URL.
