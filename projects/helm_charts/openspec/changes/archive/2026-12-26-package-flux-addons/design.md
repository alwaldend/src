## Context

Terraform loads each archive by its chart directory basename.

## Goals / Non-Goals

Use the shared packaging rules without changing chart payloads or releases.

## Decisions

Pass the chart name from each Chart.yaml and the local default target to
the package macro. Keep the Chart.yaml exports for Terraform version lookup.

## Risks / Trade-offs

A different archive layout can break offline helper resolution. Compare
the archives and rendered manifests with the previous build.
