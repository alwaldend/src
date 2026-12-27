## Context

Root policy selects skills. Infrastructure procedures share AL, Bazel and Vault contracts across many owners.

## Goals / Non-Goals

Preserve discovery names and authority. Keep workflow details with their owners and avoid touching running services.

## Decisions

Retain a single infrastructure entry point with a stage table and on-demand references. Separate skills for every provider would increase the number of routing choices. Test representative trigger assignments alongside the existing name check and exercise the credential example with a fake consumer.

## Risks / Trade-offs

Moving details can hide prerequisites. Keep offline checks, live effects and links visible where a user chooses the operation. Static checks do not measure model behavior.
