## Context

Android grants access to the selected document. Spellcheck keeps its URI
and copies the model into a private cache on first use.

## Goals / Non-Goals

Trace configuration and distinguish inference inputs from outputs.

## Decisions

Place the picker and source file outside the app. Connect Settings to
preferences and keep the model copy separate from the URI.

## Risks / Trade-offs

Check that labels on the two inference arrows remain separate at small sizes.
