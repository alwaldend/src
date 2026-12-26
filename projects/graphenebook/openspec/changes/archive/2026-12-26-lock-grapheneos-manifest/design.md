## Context

GrapheneOS publishes release manifests with explicit project commit IDs.

## Goals / Non-Goals

Refresh source pins without downloading the full Android tree.

## Decisions

Use a Git commit in a native `submanifest` and preserve the upstream project
layout. Keep project updates separate from normal Bazel fetches.

## Risks / Trade-offs

Reject releases with unresolved project revisions until reviewed.
