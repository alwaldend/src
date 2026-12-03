## Why

Operators need browser access to the Flux status UI from the DC1 LAN.

## What Changes

- Enable the Flux Operator UI with Vault OIDC and read-only Kubernetes access.
- Configure private HTTPS and automatic certificate renewal through cert-manager.
- Route the LAN Operator hostname to the worker's HTTPS NodePort.

## Capabilities

### Modified Capabilities

- infra-flux adds the Terraform-managed Operator web endpoint.

## Impact

Flux AppRole, DNS, and workload configuration change. The shared ingress
project owns removal of the earlier public route.
