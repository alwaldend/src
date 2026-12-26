## Context

Each cluster owns its LAN addresses and the namespaces eligible to claim them.
MetalLB supplies both custom resource definitions and admission validation.

## Goals / Non-Goals

Ship one reusable pair of pool and advertisement resources. The installer
owns controller installation, network reservations and workload Services.

## Decisions

Use the shared fullname helper for both objects and the pool reference.
Disable automatic assignment and require explicit namespace eligibility.
Validate list shape in Helm and let MetalLB validate the network ranges.

## Risks / Trade-offs

Install this release after the MetalLB webhook is ready. Services must
explicitly request an address or pool.
