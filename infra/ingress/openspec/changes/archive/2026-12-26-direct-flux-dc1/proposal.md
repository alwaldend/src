## Why

The Flux Operator now has a dedicated private HTTPS endpoint.

## What Changes

Document and test the public gateway and direct DC1 routes.

## Capabilities

### Modified Capabilities

- `infra-ingress` preserves public mTLS while DC1 uses cluster Traefik.

## Impact

The public proxy and client authentication configuration stay unchanged.
