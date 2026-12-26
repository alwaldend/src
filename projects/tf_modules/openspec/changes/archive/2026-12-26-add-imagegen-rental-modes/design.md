## Context

The base module and the evaluation command share a Vast.ai offer declaration.

## Goals / Non-Goals

ComfyUI defaults to short sessions. Other base module consumers keep hourly priority. This change introduces no time or traffic estimates.

## Decisions

Keep filters separate from the two ordered lists. Submit the selected list with the query so ranking precedes the result limit. The ComfyUI wrapper selects short by default. Direct base and Forge callers retain hourly priority.

## Risks / Trade-offs

Vast.ai can return ties in a different order. Secondary criteria are preferences. The price ceilings and tier checks remain mandatory.

## Verification

On 2026-12-12, read-only searches for the standard profile returned 15 offers
in each mode. Both results followed the requested primary price. Some equal
download prices came back out of hourly price order. No capacity was rented.
