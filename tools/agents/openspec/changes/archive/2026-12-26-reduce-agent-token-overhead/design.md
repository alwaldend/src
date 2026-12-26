## Context

The rollout records request usage separately from cumulative session snapshots.
A review can appear again in a new context and legitimately change verdict.

## Goals / Non-Goals

Explain the mix of work with reproducible local counts. Exclude billing estimates,
background collection, policy changes and automatic retries.

## Decisions

Read selected streams locally. Group requests by execution role, deduplicate
response identities and report repeated actions as observations only. Keep raw
inputs private. Use synthetic fixtures for comparisons and error handling.

## Risks / Trade-offs

Coverage depends on the files selected. Missing counters must remain visible.
Replay verdicts about correctness and authority stay separate from usage.
