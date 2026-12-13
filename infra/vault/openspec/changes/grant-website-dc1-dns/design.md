## Context

The website manages DNS in both views.

## Goals / Non-Goals

Isolate the website login while preserving other clients.

## Decisions

Read the direct API writer group members and publish credentials using the standard AppRole sharing convention. Remove previous grants after both consumers pass reconciliation.

## Risks / Trade-offs

Provision the account before changing the read grant. Verify a fresh website plan before releasing DNS writers.
