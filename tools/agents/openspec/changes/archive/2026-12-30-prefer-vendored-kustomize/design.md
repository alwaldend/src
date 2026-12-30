## Decisions

Use repo-kustomize for manifest authoring and repo-infra for platform registration. Keep the local overlay and remote Flux Kustomization in separate builds.

## Risks

The platform sync runs on the hub. Explicitly separate its remote reconciler from the workload resources and verify the controller identity before enabling it.
