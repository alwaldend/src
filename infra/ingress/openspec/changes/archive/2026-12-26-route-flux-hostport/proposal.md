## Why

Cluster Traefik is moving to TCP 443 on the Flux control plane. The
public gateway must follow the port published by Flux.

## What Changes

Read the HTTPS host port from the Flux access settings and check the
rendered public route offline.

## Capabilities

### Modified Capabilities

- `infra-ingress` routes the Operator to the Flux host port over WireGuard.

## Impact

Redeploy public Traefik after the cluster endpoint is ready. DNS, client
certificate authentication and backend TLS verification stay the same.
