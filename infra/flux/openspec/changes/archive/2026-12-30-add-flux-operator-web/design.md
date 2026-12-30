## Context

The bootstrap Operator starts the Git sync that installs External Secrets. During upgrades the cluster can still run an older pod without authentication.

## Goals / Non-Goals

Restore read-only access on the existing split DNS hostname. Keep Vault, gateway and credential provisioning unchanged.

## Decisions

- Use the Operator's native Secret watcher. The controller starts independently and the listener waits for a valid configuration. Mount only the public CA for Vault discovery.
- Select the updated pods with a dedicated internal Service. The existing Service also selects pre-upgrade pods. Bind the prefixed Vault group to `view` to avoid granting broad access to Secrets.
- Reconcile the certificate, Traefik Ingress, Service, NetworkPolicy and viewer binding together after their dependencies.

## Risks / Trade-offs

- A merge before the bootstrap rollout can leave the route unavailable until the Deployment updates. It must never point at the old anonymous UI.
- Flannel alone does not enforce NetworkPolicy. Authentication runs in the Operator.

## Migration Plan

Apply the bootstrap workload root and merge the Git sync registration. Check the certificate, Service endpoints and OIDC redirect. Remove the route before rolling back authentication.
