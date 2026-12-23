## Context

A local check can take several seconds, especially on first load.

## Goals / Non-Goals

Keep progress visible without changing inference or forcing animations.

## Decisions

Use the system animation preference to choose between the spinner and
a short status beside Spellchecked. The selection dialog already names
the running operation, so it can omit its animated bar.

## Risks / Trade-offs

The label takes more space than the spinner. Keep it short.
