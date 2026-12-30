## Decisions

Keep the configured platform entry point in place. Separate the current Kustomize guidance from the historical Helm proposal while preserving its references.

## Risks

A remote workload included directly in the hub build would run locally. Keep platform registration separate from the workload overlay.
