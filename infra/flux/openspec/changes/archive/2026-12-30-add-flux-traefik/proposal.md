## Why

MetalLB reserves a single ingress address on the Flux cluster. No Service claims it.

## What Changes

Reconcile a cluster-local Traefik ingress controller through Flux after the ingress pool is ready. Scope discovery to Traefik and the operator namespace.

## Capabilities

### Modified Capabilities

- `infra-flux` gains a private HTTPS ingress listener through MetalLB.

## Impact

Use the existing DNS reservation. Keep application routes, certificate requests, operator login and external gateway configuration separate.
