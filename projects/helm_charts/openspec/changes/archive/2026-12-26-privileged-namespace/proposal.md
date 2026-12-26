## Why

Clusters that run host port workloads need a dedicated Pod Security exception.
Copying a Talos manifest into every cluster ties that exception to bootstrap.

## What Changes

Package a reusable Helm chart that creates one explicitly named namespace
with privileged enforcement and retains it on uninstall.

## Capabilities

### Modified Capabilities

- `helm-charts` gains a standalone privileged namespace chart.

## Impact

The shared chart package, its offline tests and usage documentation change.
