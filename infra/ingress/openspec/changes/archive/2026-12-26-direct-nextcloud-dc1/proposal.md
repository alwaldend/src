## Why

The NAS will handle local Nextcloud HTTPS. The dedicated DC1 proxy can retire.

## What Changes

Remove the LAN guest, private proxy DNS, enrollment, routing exceptions and
discovery identity. Send public traffic to the new NAS HTTPS address.

## Capabilities

### Modified Capabilities

- `infra-ingress` retains public routing, mTLS and WireGuard.
- `lan-ingress` retires both LAN proxy routes.
- `xenorchestra-guest` retires the DC1 VM.

## Impact

Coordinate with the NAS rollout. Drain cached DNS answers before retiring
the VM. Keep provider access for the reviewed Terraform removal.
