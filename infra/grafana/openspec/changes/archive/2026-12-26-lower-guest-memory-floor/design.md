## Context

The running VM advertises balloon support and a static minimum of 1 GiB.

## Goals / Non-Goals

Increase reclaimable capacity without resizing the maximum or changing other guests.

## Decisions

Override the shared module minimum at the call site.

## Risks / Trade-offs

Hourly averages can hide spikes. Monitor guest memory pressure when the host reclaims RAM.
