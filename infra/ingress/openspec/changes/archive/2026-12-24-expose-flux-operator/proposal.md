## Why

The Flux Operator UI needs a standard HTTPS URL on both networks.

## What Changes

- Use split DNS, DC1 HTTPS routing and public mutual TLS.

## Capabilities

### Modified Capabilities

- infra-ingress selects the gateway by DNS view.

## Impact

The shared ingress Ansible package reads the Flux worker address and NodePort.
