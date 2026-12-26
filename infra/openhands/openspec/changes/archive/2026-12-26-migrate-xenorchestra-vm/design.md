## Context

Preserve component keys and per-guest fixed memory and disk sizes.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

Use a state move for each existing address. Retain fixed RAM for this workload.

## Risks / Trade-offs

Check the owning plan for replacements or disk changes before rollout.
