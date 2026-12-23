## Context

Android editors start selection actions for a result in their own task.

## Goals / Non-Goals

Preserve the caller and existing drafts. Leave window positioning to Android.

## Decisions

Launch a new document for each selection from a displayless activity.
Keep the quick action in the calling task. Verify resolution order and distinct tasks.

## Risks / Trade-offs

Host apps may reorder actions. Each open draft adds an entry in Recents.
