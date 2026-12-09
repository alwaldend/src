## Context

MLflow 3.18 exposes separate management operations for connections, models, and endpoints.

## Goals / Non-Goals

Create a usable single-model gateway endpoint through Terraform. Advanced routing, budgets, and permissions are outside this change.

## Decisions

Use the same plugin framework and packaging as the Vast.ai provider. Link resources by their MLflow identifiers. Use a write-only API key and persisted revision for rotation. Read metadata by ID and treat a confirmed missing resource as absent.

## Risks / Trade-offs

A lost create response may leave a resource that must be imported by ID. Write-only values require Terraform 1.11 or newer.
