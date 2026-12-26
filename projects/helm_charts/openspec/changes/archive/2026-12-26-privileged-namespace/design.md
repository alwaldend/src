## Context

Helm stores its release before creating chart resources.

## Goals / Non-Goals

Share namespace creation across clusters. Each workload keeps its own policy.

## Decisions

Require a valid `fullnameOverride` so the target is explicit and the shared
fullname helper cannot silently truncate it. Use a separate release namespace.

## Risks / Trade-offs

Retaining the namespace protects its contents on uninstall. Administrators
must restrict writes while the privileged label remains in effect.
