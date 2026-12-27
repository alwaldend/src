## Context

The root routing table chooses a workflow. AL also selects individual OpenSpec operations and supplies generated copies for discovery.

## Goals / Non-Goals

Keep the same skill names, publication gates and CLI behavior. A package check should lead to the same procedure from maintenance, delivery or a direct request.

## Decisions

Point callers to the existing Bazel execution skill. Repeating command selection in each caller would leave multiple places to maintain it. Keep the distinction between planning, implementation and resumption in the AL OpenSpec table so each upstream operation still has one route.

## Risks / Trade-offs

An outdated discovery copy can preserve old advice. Regenerate twice and compare the copies with their canonical sources.
