## Context

The previous layout grew with content and replaced the result during checks.

## Goals / Non-Goals

Keep both fields and their controls steady during edits and generation.

## Decisions

Split the available height with Compose weights. Reserve a minimum height
for small windows and large fonts. Each text field scrolls inside its own
area. Keep the last completed result and its statistics together until the
current request succeeds. Clear them on blank input or a model change.

## Risks / Trade-offs

The runtime can omit token data. Always report measured elapsed time.
