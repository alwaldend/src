## Why

The Flux workload root currently implements Traefik defaults and pod
admission resources in Terraform.

## What Changes

Install the shared chart in the existing Traefik release. Keep the
mirrored image, namespace and gateway port in the caller's inventory.

## Capabilities

### Modified Capabilities

- `infra-flux` consumes the shared HTTPS host port chart.

## Impact

Talos still creates the namespace. The public route stays unchanged.
