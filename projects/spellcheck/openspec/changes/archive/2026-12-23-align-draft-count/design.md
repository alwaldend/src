## Context

The Material field has 16 dp of internal horizontal padding.

## Goals / Non-Goals

Align the count without moving the actions or resizing the field.

## Decisions

Apply the matching start inset to the count.

## Risks / Trade-offs

Compare the start coordinates in the empty and populated states.
