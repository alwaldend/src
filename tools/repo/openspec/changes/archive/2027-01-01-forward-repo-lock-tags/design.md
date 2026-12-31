## Context

Bazel selects the filegroup, updater and generated diff test independently.

## Goals / Non-Goals

Support explicit lock selection without changing how Repo resolves revisions.

## Decisions

Pass the caller's tags to the filegroup, source writer and test suite.
The source writer forwards them to its diff test.

## Risks / Trade-offs

A future source writer could add an untagged helper. Exercise wildcard
selection with the external lock unavailable.
