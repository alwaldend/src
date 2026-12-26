## Why

The Flux Operator now targets a single Talos control plane. The previous
worker address would leave public ingress without a valid backend.

## What Changes

Use the control plane's HTTPS NodePort over WireGuard and remove the
worker subnet from the prepared pod routes. Let Flux read the existing
public peer address for its API firewall.

## Capabilities

### Modified Capabilities

- `infra-ingress` routes the Operator through the single Flux node.

## Impact

The Ansible gateway and RouterOS configuration share the revised inventory.
Direct pod routing remains paused. No live changes are included.
