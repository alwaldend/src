## Context

Concurrent workers search for capacity using the shared Vast.ai declaration.

## Goals / Non-Goals

The evaluator retains its parallel reservations, exclusions and cleanup policy. This change introduces no time or traffic estimates.

## Decisions

Read the selected order during preflight, then reserve the first eligible offer in API order. Keep exclusion and availability checks under the existing lock.

## Risks / Trade-offs

The server controls ties. The controller must keep filtering invalid or unavailable offers without changing their relative order.

## Verification

`TestRentalMode` in `//projects/comfyui_tools/test/evaluation:evaluation_test`
selected offer 1 at USD 0.001/GB and USD 0.80/hour by default and for explicit
`short`. With `long-running` it selected offer 2 at USD 0.03/GB and USD 0.50/hour.
An unknown mode failed before the first search. All simulated rentals were released.
