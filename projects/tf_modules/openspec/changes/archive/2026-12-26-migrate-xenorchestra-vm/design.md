## Context

Provide static lifecycle variants for first-boot keys, Talos seeds and destruction protection.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

Use static Terraform lifecycle overrides alongside a link to the shared source.
This keeps a single resource definition and stable addresses.

## Risks / Trade-offs

Check the owning plan for replacements or disk changes before rollout.
