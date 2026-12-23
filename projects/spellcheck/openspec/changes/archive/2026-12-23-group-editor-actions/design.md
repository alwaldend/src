## Context

The upper-right clipboard action must stay easy to tap.

## Goals / Non-Goals

Give clear an explicit label and keep it away from copy.

## Decisions

Keep the word count and Material button above the scrolling field. Keep one cleared draft in memory
until the user restores it or enters new text. Leave the clipboard untouched.

## Risks / Trade-offs

Check that a new draft cannot be overwritten by undo and that keyboard
visibility does not change while clearing or restoring.
