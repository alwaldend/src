## Context

Bazel needs an overridden module's definition during module discovery.

## Goals / Non-Goals

Keep unrelated builds independent of Git remotes. Preserve lock ownership
and existing dependency approval requirements.

## Decisions

Use a pinned repository rule when only Git sources are needed. Explain
when extensions can still trigger a fetch and what a BUILD overlay controls.

## Risks / Trade-offs

A repository rule does not resolve an upstream module's own dependencies.
Use it when the consumer already supplies the needed build rules.
