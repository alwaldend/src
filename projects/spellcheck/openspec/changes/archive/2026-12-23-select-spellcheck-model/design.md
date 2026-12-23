## Context

The editor and selection actions share a pass-through operation.

## Goals / Non-Goals

Choose a model without losing the draft. Inference is outside this increment.

## Decisions

Use a separate Material settings screen with one radio group. Remember the
selection in app preferences and use persisted Android read grants for the
model list. Resolve names in the background. Removing a grant leaves the
source file untouched.

## Risks / Trade-offs

Use No model when the selected document is missing. Explain that selecting
a model does not yet change the output.
