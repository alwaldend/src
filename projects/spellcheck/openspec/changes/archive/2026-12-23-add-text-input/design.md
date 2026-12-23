## Context

The launcher uses Compose and Material 3.

## Goals / Non-Goals

Support local editing without settings or inference.

## Decisions

Keep the draft in saved activity state. Put an accessible copy button at the
top right of a populated field and keep paste available for an empty draft.

## Risks / Trade-offs

Check that multiline text survives copying and that clearing hides copy.
