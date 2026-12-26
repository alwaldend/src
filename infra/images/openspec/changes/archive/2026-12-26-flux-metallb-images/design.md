## Context

The MetalLB publisher already owns the controller and speaker digests.

## Goals / Non-Goals

Reuse the digests without changing the mirrors.

## Decisions

Export the inventory to the Flux workload package using the existing
Traefik image package pattern.

## Risks / Trade-offs

Validate both image references in the consuming Terraform test.
