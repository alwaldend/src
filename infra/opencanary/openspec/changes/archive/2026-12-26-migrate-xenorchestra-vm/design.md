## Context

Use 1–2 GiB dynamic memory and preserve the decoy network identity.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

The guest advertised balloon support on 2026-12-26. Across 168 hourly
averages, estimated use reached 632 MiB. Keep the existing maximum.

## Risks / Trade-offs

Hourly averages hide spikes. Confirm the floor under load before rollout.
