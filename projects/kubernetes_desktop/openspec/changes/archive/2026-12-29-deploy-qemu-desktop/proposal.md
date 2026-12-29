## Why

The disposable guest starts Talos but has no Kubernetes cluster to receive
desktop resources. Iterating on manifests should keep the running guest.

## What Changes

Bootstrap the fresh node at launch, wait for Kubernetes readiness and
apply the development Kustomization. Add a separate command to reapply it.
Keep a disconnected boot mode for testing the OS alone.

## Capabilities

### Modified Capabilities

- `qemu-boot` will support a connected start and local redeployment.

## Impact

Only the desktop project changes. It reuses the repository Talos and
kubectl clients. Client credentials last for one local QEMU session.
