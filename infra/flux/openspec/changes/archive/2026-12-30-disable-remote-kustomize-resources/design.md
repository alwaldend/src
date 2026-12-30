## Decisions

Append `--no-remote-bases=true` to the kustomize-controller Deployment through the existing FluxInstance patches. This applies to every build without changing the source controller, Helm workload identity or remote destinations. Bump the chart version so the workload root detects the change.

## Risks

Existing remote bases would fail on reconciliation. The checked-in platform sync root currently has no resources. Future deployments must include all nested dependencies in the source artifact.
