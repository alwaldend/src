## Context

A manifest branch can move, and a Git checkout contains machine-specific state.

## Goals / Non-Goals

Provide a repeatable source tree without building Android.

## Decisions

Consume standalone manifests with explicit commit IDs. Use the packaged
Repo client at fetch time, verify the resulting project revisions, and remove
Git and Repo metadata before reporting reproducibility. Keep release selection in the consumer.
Use Repo to fetch a pinned child manifest during lock generation.

## Risks / Trade-offs

Only flattened locks with pinned projects and explicit file mappings are
supported. Check independent fetches after moving a fixture branch.
