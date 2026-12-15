## Why

The bare public ingress hostname presents a fallback certificate. Operators
need a simple HTTPS probe that does not depend on an application.

## What Changes

Serve an empty 418 on the public ingress hostname with a dedicated ACME
certificate and the existing mandatory client authentication policy.

## Capabilities

### Modified Capabilities

- `infra-ingress` adds an authenticated probe while preserving service authentication.

## Impact

Only the public Traefik configuration changes. Deployment is separate.
