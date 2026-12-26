## Context

The retired setup and workload states were emptied. The Flux identity,
API and control-plane records and Xen Orchestra resource set remain.

## Goals / Non-Goals

Provision one schedulable Talos VM and preserve the Operator access
contract. Leave MetalLB, direct pod access and Harbor out of this deployment.

## Decisions

Use the shared module's single-node scheduling and storage defaults with
two vCPUs and a 2–4 GiB memory range for Flux. Keep the setup independent of
Kubernetes credentials so it can produce the CA before the workload login.

Keep controller installation separate from dependent custom resources.
The pinned Flux Operator and cert-manager charts template their CRDs.
Helm must discover the Issuer and FluxInstance APIs before submitting
the corresponding resources. Preserve the existing HTTPS NodePort and
certificate checks without granting Traefik host port privileges.

## Risks / Trade-offs

The 2 GiB floor is the Talos minimum. Verify workload capacity under pressure.
A reboot interrupts all reconciliation and the UI. Only one etcd member
exists. Check backups and the node's pod CIDR before any later routing work.
