## Why

Operators need browser access to the Flux status UI on the LAN and through public mTLS.

## What Changes

- Enable the Flux Operator UI with Vault OIDC and read-only Kubernetes access.
- Configure private HTTPS and automatic certificate renewal through cert-manager.
- Route the Operator hostname through split DNS on port 443.

## Capabilities

### Modified Capabilities

- infra-flux adds the Terraform-managed Operator web endpoint.

## Impact

Flux AppRole, DNS, and workload configuration change. The shared ingress
project terminates TLS on both gateways and requires public mTLS.
