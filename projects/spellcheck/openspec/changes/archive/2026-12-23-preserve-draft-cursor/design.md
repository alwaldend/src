## Context

The full-height text field maps taps below the last line onto that line.

## Goals / Non-Goals

Preserve the selection on blank-space taps and leave text gestures to Compose.

## Decisions

Let the editable control grow with its text up to the available height.
Keep the surrounding filled surface and handle taps in its unused space
by requesting focus and showing the keyboard.

## Risks / Trade-offs

The touch region for resuming must leave text selection, copy and internal
scrolling intact. Test both direct editing and taps below a short draft.
