## Why

The existing Flux Operator package provides a CLI and chart mirror. A local Kustomize base needs a checked-in release manifest that works without fetching upstream resources during reconciliation.

## What Changes

Pin the published installation YAML and license in the existing package. Add a Bazel updater, freshness tests and a local Kustomize entry point.

## Capabilities

### Modified Capabilities

- `third-party-flux-mirror` gains a reproducible manifest source independent of the chart and image publishers.

## Impact

Verify release integrity, the offline build and repeatable updates. The Images project owns the matching operator image pin. The chart, CLI and cluster stay unchanged.
