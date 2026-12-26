## Context

Use 2–4 GiB dynamic memory and keep the 40 GiB metrics disk.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

The guest advertised balloon support on 2026-12-26. Across 168 hourly
averages, estimated use reached 872 MiB. Keep the existing maximum.

## Risks / Trade-offs

Hourly averages hide spikes. Confirm the floor under load before rollout.
