## Context

The existing inventory accepts a single control plane. Talos 1.14 gives
that node a `NoSchedule` taint even when no worker exists.

## Goals / Non-Goals

Enable application workloads on one VM. Leave capacity, addressing,
ingress and storage policy to the caller.

## Decisions

Default `single_node` to false so provisioning a control plane ahead of
workers keeps its existing behavior. Validate the node count and reuse
the bootstrap control-plane check. Remove only the control-plane taint
in a built-in Talos patch before applying caller patches.

## Risks / Trade-offs

The sole node hosts both the control plane and workloads. Its downtime
affects all services and it holds the only etcd member.
