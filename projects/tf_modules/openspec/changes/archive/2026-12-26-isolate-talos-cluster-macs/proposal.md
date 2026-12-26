## Why

Two clusters sharing a LAN can reuse a default node name and get the
same MAC address. The module example also links two YAML files that the
documentation package omits.

## What Changes

Scope VM MAC addresses to the cluster and hostname. Package the example
patches at their documented paths.

## Capabilities

### Modified Capabilities

- `project-tf-modules` will distinguish repeated node names across clusters.

## Impact

The unreleased module has no deployed consumers.
