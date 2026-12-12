## Context

The Images AppRole needs to publish the relocated OCI mirrors.

## Goals / Non-Goals

Include the Images identity in Forgejo login and package writers.
Keep upstream versions, digests and registry paths unchanged.

## Decisions

Resolve the standalone entity by name and grant direct membership.
Keep the Helm publisher and other groups unchanged.

## Risks / Trade-offs

The Vault and Forgejo roots require separate authorized deployment.
This change grants no live permissions.
