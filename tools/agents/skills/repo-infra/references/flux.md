# Flux deployments

Keep application inputs in `infra/<project>/flux/<release>/`. Use the same
layout for a release-specific Helm chart, a Kustomize overlay or plain
manifests. For example, Harbor's registry belongs in
`infra/harbor/flux/registry/`. Keep reusable component charts in
`infra/<project>/charts/<chart>/` and shared charts in
`projects/helm_charts/charts/<chart>/`.

The [platform sync root](../../../../../infra/flux/README.md#git-sync) is
`infra/flux/sync/`. Its Kustomize resources run on the Flux cluster.
Register the target connection and remote `HelmRelease` or Flux
`Kustomization` there. Keep the destination and deployment identity under
platform control. Reference the project path through the shared Git source
and set `spec.kubeConfig` on the remote reconciler. Never include a
project's workload directory in the hub's Kustomize resources.
