## Why

Harbor needs a Kubernetes API name that central Flux can use without
changing the registry URL used by clients and Vault.

## What Changes

Extend Harbor's private DNS inventory for one Talos node and document
how Flux will deploy Harbor on that cluster.

## Capabilities

### Modified Capabilities

- `infra-harbor` gains a separate DC1 control plane and API endpoint.

## Impact

Keep the existing AppRole, DNS backend and registry records. This change
does not provision a VM, install Harbor or publish DNS.
