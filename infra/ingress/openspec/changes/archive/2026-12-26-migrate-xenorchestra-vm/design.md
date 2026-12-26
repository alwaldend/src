## Context

Use 1–2 GiB dynamic memory on the LAN guest and leave Yandex Cloud unchanged.

## Goals / Non-Goals

Adopt the shared VM policy without deployment. Preserve instance identity.

## Decisions

The guest advertised balloon support on 2026-12-26. Across 168 hourly
averages, estimated use reached 560 MiB. Keep the existing maximum.

## Risks / Trade-offs

Hourly averages hide spikes. Confirm the floor under load before rollout.
