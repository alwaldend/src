## Why

Clusters can reuse the same MetalLB and Traefik releases with their own
network allocation and Kubernetes provider.

## What Changes

Add `helm_metallb` for a dedicated speaker namespace, controller and
layer 2 pool. Add `helm_traefik` for an HTTPS LoadBalancer Service.

## Capabilities

### New Capabilities

- `helm-ingress` composes layer 2 allocation and HTTPS ingress across clusters.

## Impact

The modules use the existing pinned Helm provider, charts and image
inventory format. Callers supply the provider and image pins.
