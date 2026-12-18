## Why

Project teams need a way to ship applications to existing clusters without
permission to run workloads on the Flux cluster.

## What Changes

- Document how a platform-owned remote HelmRelease consumes a project chart.
- Explain the Git, identity and Kubernetes permissions behind that separation.

## Capabilities

No requirements change. The guide describes a proposed deployment model.

## Impact

Only the Flux documentation changes. Bootstrap and live clusters stay as they
are.
