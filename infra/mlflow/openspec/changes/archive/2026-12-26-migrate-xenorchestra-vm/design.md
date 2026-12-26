## Context

Keep 4 GiB fixed. The highest hourly average reached 2934 MiB. Preserve disk order from storage.json.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

Use a state move for each existing address. Retain fixed RAM for this workload.

## Risks / Trade-offs

Check the owning plan for replacements or disk changes before rollout.
