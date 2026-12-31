## Context

The dev folder account already supplies the builder's Terraform provider.

## Goals / Non-Goals

Inspect the folder without accessing Terraform state or changing permissions.

## Decisions

Select just the existing injector with a dedicated label. Reuse the pinned
service account helper to isolate the CLI profile from the operator's home.

## Risks / Trade-offs

The folder account can administer resources. Use only read commands. It may
lack cloud quota access, in which case report the denial.
