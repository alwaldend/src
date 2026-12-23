## Context

On Android 15 the empty field shrank from 1350 to 594 pixels when the keyboard opened.

## Goals / Non-Goals

Keep typing stable and preserve the complete draft and clipboard actions.

## Decisions

Use Material 3 line limits and supporting text. Reserve a trailing slot for
the top-right clipboard button. Keep clear separate from copy.

## Risks / Trade-offs

Check keyboard transitions, long input, clearing and multiline clipboard access.
