## Why

Terraform tracks `flux-system` through the last-applied annotation. Flux Operator also reconciles that Namespace and strips the annotation, leaving a recurring update that Terraform cannot apply.

## What Changes

- Keep the Namespace in bootstrap and exclude its duplicate from the FluxInstance build.
- Retain Pod Security warnings and prune protection through the transition.
- Document how to migrate an existing cluster and check for drift.

## Capabilities

### Modified Capabilities

- `infra-flux` gives the bootstrap root sole responsibility for the Flux namespace.

## Impact

Only the Flux bootstrap namespace and FluxInstance manifests change. Existing state addresses and controllers remain in place.
