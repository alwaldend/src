## Why

The Flux Operator UI uses the worker's private HTTPS NodePort for now.

## What Changes

- Remove the Operator route from the shared Traefik route map.

## Capabilities

### Modified Capabilities

- infra-ingress serves the other public routes independently of Flux.

## Impact

The shared ingress Ansible package drops its Flux DNS input.
