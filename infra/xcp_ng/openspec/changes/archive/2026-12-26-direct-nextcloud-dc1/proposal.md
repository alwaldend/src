## Why

Public ingress no longer needs to provision a DC1 gateway.

## What Changes

Remove the guest template, LAN network and local storage from the ingress
resource set after retiring the VM. Keep its subject and dedicated NAS storage.

## Capabilities

- Modify `infra-xcp-ng` to remove the LAN ingress provisioning requirement.

## Impact

Only the ingress identity loses guest provisioning access in DC1.
