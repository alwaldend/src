# Register a remote Flux deployment

Follow `repo-kustomize` for first-party overlays in `projects/kustomization/`,
vendored inputs and workload credentials. Keep the platform sync separate.

The project's `kustomization.yaml` is a Kustomize build file. Reserve
`infra/flux/sync/` for the [platform sync root](../../../../../infra/flux/README.md#git-sync).
Before registering a deployment, verify that the hub has a Flux installation,
a Git source and a root Kustomization watching that path. Register a separate
[Flux Kustomization](https://fluxcd.io/flux/components/kustomize/kustomizations/#kubeconfig-remote-clusters)
there for each remote deployment. Keep its destination and identity under
platform control.

- Set `spec.sourceRef` to the hub's configured GitRepository and
  `spec.path` to the project overlay, for example
  `./projects/kustomization/harbor/registry`. Verify that the Git
  artifact includes every referenced directory, including vendored bases.
- Set `spec.kubeConfig.configMapRef.name` to the platform's target ConfigMap
  in the Flux Kustomization's namespace. Omitting `spec.kubeConfig` selects
  the hub. Never list the remote workloads in the hub's own `resources`.
- Before activation, verify that `kustomize-controller` can reference the
  source across namespaces and use the target workload identity. Check
  that it enforces local resources with `--no-remote-bases=true`.

## Verify offline

Once both directories exist, build them separately from the repository
root. Substitute the actual project path for this example.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/projects/kustomization/harbor/registry"
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/sync"
```

Check the workload namespaces, images, RBAC and Secret references. Inspect
the hub output for the remote path, source and target and confirm it contains
no application workloads. An offline build cannot verify remote access.
