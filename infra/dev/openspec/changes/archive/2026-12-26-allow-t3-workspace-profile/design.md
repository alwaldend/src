## Context

Codex resolves the T3 Code sandbox request to a built-in profile before starting a turn.

## Goals / Non-Goals

Support that request while preserving existing approvals, network controls and defaults.

## Decisions

Allow the named built-in profile in the managed requirements. Changing the default alone would leave explicit requests blocked.

## Risks / Trade-offs

Any client can select the built-in workspace profile. It lacks the additional cache grants of the host profile. Clients that need those grants can select `host-bot`.
