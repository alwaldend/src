## Context

Talos trusts the subject `system:serviceaccount:<cluster>:<cluster>-deployer`. Platform Git sync already applies local Kustomize resources on the hub.

## Goals / Non-Goals

Create accounts from one list. Leave remote configuration, access grants and workloads to their existing owners.

## Decisions

Platform sync owns the shared base and cluster overlays under `infra/flux/sync/deployers/`. Each overlay sets a namespace and a name prefix on the base. The parent Kustomization lists the overlay directories. Cluster setup reads those directory names for the existing API allowlist. The platform build renders all identities offline.

## Risks / Trade-offs

Harbor grants cluster administration to its subject. Protect the list and the ability to create pods or request tokens in target namespaces. Preserve namespaces on removal so that other resources survive. Revoke remote trust before removing a target.
