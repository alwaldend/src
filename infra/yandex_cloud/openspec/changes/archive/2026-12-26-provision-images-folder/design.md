## Context

The general AppRole group also grants PKI and child token permissions.

## Goals / Non-Goals

Provision Images without granting these unrelated permissions.

## Decisions

Resolve the standalone Vault identity by name and combine it with group
members by entity name. Preserve all existing module keys.

## Risks / Trade-offs

The Images AppRole must exist before organization planning.
