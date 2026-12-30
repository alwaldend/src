# Register a remote Flux deployment

Follow `repo-kustomize` for first-party overlays in `projects/kustomization/`,
vendored inputs and workload credentials. Keep the platform sync separate.

The project's `kustomization.yaml` is a Kustomize build file. The
[platform sync root](../../../../../infra/flux/README.md#git-sync) at
`infra/flux/sync/` runs on the Flux cluster. Register a separate
[Flux Kustomization](https://fluxcd.io/flux/components/kustomize/kustomizations/#kubeconfig-remote-clusters)
there for each remote deployment. Keep its destination and identity under
platform control.

- Set `spec.sourceRef` to the shared `flux-system` GitRepository in the
  `flux-system` namespace and `spec.path` to the project overlay, for
  example `./projects/kustomization/harbor/registry`. Verify that the Git
  artifact includes every referenced directory, including vendored bases.
- Set `spec.kubeConfig.configMapRef.name` to the platform's target ConfigMap
  in the Flux Kustomization's namespace. Omitting `spec.kubeConfig` selects
  the hub. Never list the remote workloads in the hub's own `resources`.
- Before activation, verify that `kustomize-controller` can reference the
  source across namespaces and use the target workload identity. Check the
  [FluxInstance controller patches](../../../../../infra/flux/charts/flux-instance/templates/instance.yaml.tpl).
  A feature gate on `helm-controller` applies only to that controller.

## Verify offline

Build the two roots separately from the repository root. Substitute the
actual project path for this example.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kustomization/harbor/registry"
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/sync"
```

Check the workload namespaces, images, RBAC and Secret references. Inspect
the hub output for the remote path, source and target and confirm it contains
no application workloads. An offline build cannot verify remote access.
