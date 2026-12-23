## Context

The title and clear button compete for space on narrow screens.

## Goals / Non-Goals

Reserve the top bar for app actions. Keep the editor independent of settings.

## Decisions

Place a fixed-height action row above the field. Reserve its space even
when the draft is empty so the first keystroke does not move the field.

## Risks / Trade-offs

Check the field position and long draft scrolling with the keyboard open.
