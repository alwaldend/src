## Context

Core Vault owns separate policies for group and entity lookup.

## Goals / Non-Goals

Allow callers to select either permission without changing operator access or KV grants.

## Decisions

Append the selected policy names after caller-supplied policies on the role token.
Keep both options disabled unless the caller requests them.

## Risks / Trade-offs

A default grant could broaden unrelated identities. Test all four combinations
and verify the existing MikroTik plan remains unchanged.
