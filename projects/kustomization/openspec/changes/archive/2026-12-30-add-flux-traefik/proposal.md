## Why

The current Traefik example relies on a HelmRelease and Gateway API. The Flux cluster needs the Kubernetes Ingress provider from a local Kustomization.

## What Changes

Provide a reusable non-root Traefik installation with HTTPS, an explicit IngressClass and namespaced service discovery.

## Capabilities

### Modified Capabilities

- `project-kustomization` gains a reusable Kubernetes Ingress controller.

## Impact

Consume the existing Forgejo image inventory. Keep MetalLB selection and additional namespaces with the cluster.
