## Context

The Material filled field defaults to top-only rounding.

## Goals / Non-Goals

Keep the filled editor, sizing, automatic focus and clipboard actions.

## Decisions

Apply the shared medium shape and hide both bottom indicators. Use the
surface color when focused and the surface variant when unfocused.

## Risks / Trade-offs

Check the corners and bottom edge in both light and dark themes.
