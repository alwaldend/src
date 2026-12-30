## Why

The Talos cluster and Flux Operator overlay exist, but no deployment root owns the operator.

## What Changes

Add a standalone Terraform root for the local operator overlay. Use the existing workload state path, Vault identity and Kubernetes CA. Apply the namespace and CRDs before the operator resources and wait for the Deployment.

## Capabilities

### Modified Capabilities

- `infra-flux` gains an independently managed Flux Operator bootstrap.

## Impact

Keep cluster setup, Git reconciliation, ingress and target identities separate. Verify the root and render offline. No live change is included.
