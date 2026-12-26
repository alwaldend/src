## Why

Clusters that use host ports need the same non-root Traefik settings,
single-node upgrade strategy and admission restrictions.

## What Changes

Package the shared `alwaldend-traefik-host-port` chart with the upstream
Traefik chart and the default helper library.

## Capabilities

### Modified Capabilities

- `helm-charts` provides a reusable HTTPS host port release.

## Impact

Callers supply a prepared namespace, an image and the host port.
