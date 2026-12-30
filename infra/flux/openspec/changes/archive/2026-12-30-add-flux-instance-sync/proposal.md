## Why

The installed operator needs a FluxInstance and a trusted Git source to reconcile platform resources.

## What Changes

Compose the operator, public server CA and FluxInstance in a single bootstrap Kustomization. Add the initial platform sync directory.

## Capabilities

### Modified Capabilities

- `infra-flux` gains a separate instance stage and a Git sync entry point.

## Impact

Retain the existing operator resources and state. No live operation, ingress or remote deployment is included.

The Flux project owns the cluster-specific instance and consumes the reusable operator and CA packages.
