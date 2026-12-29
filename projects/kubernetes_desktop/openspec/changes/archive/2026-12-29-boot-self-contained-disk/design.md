## Context

The earlier launcher attached a read-only NoCloud seed at every boot.

## Goals / Non-Goals

Boot a single disk. Kubernetes bootstrap and graphical sessions remain separate.

## Decisions

Use a metal disk with an embedded machine configuration and serial console.
Let the launcher use the same local disk builder as the export command.

## Risks / Trade-offs

Copies share credentials. Use one private export per node.
