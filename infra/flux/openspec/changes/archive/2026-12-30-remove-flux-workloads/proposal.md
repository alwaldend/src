## Why

Retire the current Helm deployment and leave the single-node Talos cluster available for a new bootstrap.

## What Changes

Remove the workload Terraform root, FluxInstance and Operator ingress charts, their build and login targets, tests and empty sync entry point. Keep cluster setup, DNS, the AppRole, issuer metadata and shared package sources.

## Capabilities

### Modified Capabilities

- `infra-flux` retains provisioning and issuer publication independently of the workload lifecycle.

## Impact

The Operator UI, Git reconciliation, Harbor deployment identity and anonymous issuer discovery grant go away. External DNS and gateway routes remain reserved. No replacement deployment is introduced.
