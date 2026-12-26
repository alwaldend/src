## Context

Use 2–4 GiB dynamic memory and retain the 20 GiB system disk.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

The guest advertised balloon support on 2026-12-26. Across 168 hourly
averages, estimated use reached 798 MiB. Keep the existing maximum.

## Risks / Trade-offs

Hourly averages hide spikes. Confirm the floor under load before rollout.
