## Context

The site has a Yandex folder and an AppRole. DNS deployment precedes a
serving endpoint.

## Goals / Non-Goals

Publish authority for one hostname. Keep address allocation, compute and
website activation outside both DNS roots.

## Decisions

Use the global DNS module for the parent NS pair and a separate Yandex
root for the child zone. Both read the same owner declaration and have
distinct Vault backends. Resolve the named public address only when
publishing the apex. No hosting state access is required.

## Risks / Trade-offs

Create and verify the child zone before publishing the parent records.
Cached negative answers can delay discovery. Publishing an A record needs
a subsequent reviewed change when the address exists.
