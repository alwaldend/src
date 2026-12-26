## Context

The rental image packages the pinned Blender distribution. The workstation
can finish an edit after downloading the clean frames.

## Goals / Non-Goals

Explain how to check GPU use, recover a partial sequence and avoid
unnecessary rental time. Keep lifecycle commands in the existing runbook.

## Decisions

Put the remote steps beside the local execution modes. Use the existing
render manifest to decide which frames can be reused.

## Risks / Trade-offs

A timed-out connection can hide a running job. An incomplete local copy
can lose frames at release. Check both ends before retrying or releasing.
