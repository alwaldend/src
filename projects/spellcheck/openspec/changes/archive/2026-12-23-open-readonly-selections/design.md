## Context

The caller reports editability when it invokes a selection action.

## Goals / Non-Goals

Keep editable replacement and give read-only selections a copyable result.

## Decisions

Share the existing new-document launch between both actions. Treat an absent
editability flag as read-only so the source never receives an unexpected edit.

## Risks / Trade-offs

Both actions open drafts on read-only text. The host controls the visible menu.
