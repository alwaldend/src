## Context

A bright outline surrounds the draft whenever it has focus.

## Goals / Non-Goals

Reduce visual emphasis without changing the action row or undo behavior.

## Decisions

Use Material 3 TextButton for both actions and retain the standard touch target.
Use the shared surface and outline colors for a filled Material 3 TextField.

## Risks / Trade-offs

Verify the word count and editor position when the label changes.
