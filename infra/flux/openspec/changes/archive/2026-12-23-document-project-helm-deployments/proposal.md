## Why

Project teams need a way to ship applications to existing clusters without
permission to run workloads on the Flux cluster.

## What Changes

- Show how one Forgejo repository supplies platform configuration and project
  charts to central Flux.
- Explain Terraform bootstrap, Vault authentication and how each target
  cluster verifies its project's deployment identity.

## Capabilities

No requirements change. The guide describes a proposed deployment model.

## Impact

Only the Flux documentation changes. Bootstrap and live clusters stay as they
are.
