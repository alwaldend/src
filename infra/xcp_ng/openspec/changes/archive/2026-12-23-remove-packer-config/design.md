## Context

The retired installer targets were the sole consumers of the dedicated
Packer authentication configuration.

## Goals / Non-Goals

Preserve the host login and the existing Xen Orchestra template imports.

## Decisions

Keep the shared XCP-ng configuration and its callers unchanged.

## Risks / Trade-offs

Build both base image import commands to verify their dependencies.
