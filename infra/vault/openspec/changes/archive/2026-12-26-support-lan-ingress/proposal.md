## Why

The DC1 ingress guest needs scoped TLS certificate issuance under the existing
ingress AppRole. See the [LAN ingress change](../../../../../ingress/openspec/changes/archive/2026-12-26-add-lan-ingress/proposal.md).

## What Changes

- Grant the ingress AppRole enrollment for the LAN ingress hostname.
- Transfer ingress-owned Vault resources to a standalone Terraform root and
  retain shared Vault memberships by resolving the existing identity by name.

## Capabilities

### Modified Capabilities

- `infra-vault` covers LAN ingress enrollment.

## Impact

Vault Terraform in DC1.
