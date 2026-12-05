## Why

The [LAN ingress guest](../../../../ingress/openspec/changes/add-lan-ingress/proposal.md)
needs a Xen Orchestra resource set for provisioning.

## What Changes

- Register the existing ingress AppRole with the DC1 Fedora guest inventory.

## Capabilities

### Modified Capabilities

- `infra-xcp-ng` covers the LAN ingress resource set.

## Impact

Xen Orchestra Terraform inventory.
