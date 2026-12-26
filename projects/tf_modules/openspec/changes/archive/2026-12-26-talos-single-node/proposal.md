## Why

A Talos control plane normally repels application pods. A small cluster
should be able to run them on its only VM without a worker or a custom patch.

## What Changes

Add a `single_node` option to the XCP-ng Talos module. Validate the
inventory and make the sole control plane schedulable when enabled.

## Capabilities

### Modified Capabilities

- `project-tf-modules` gains opt-in single-node workload scheduling.

## Impact

Existing callers keep their scheduling defaults. Only module source,
offline tests and documentation change. No cluster is deployed.
