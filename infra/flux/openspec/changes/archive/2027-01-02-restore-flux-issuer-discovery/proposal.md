## Why

Removing the Flux Helm release also removed discovery access. The API now returns HTTP 403 when a target fetches the issuer metadata or signing keys anonymously.

## What Changes

- Restore the built-in discovery role binding in the Flux bootstrap.
- Test the rendered grant and document how to check both endpoints.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `infra-flux` assigns service account issuer discovery to bootstrap.

## Impact

Only clients that can reach the private API and pass its anonymous path filter can use the grant. Deployment identities remain separate.
