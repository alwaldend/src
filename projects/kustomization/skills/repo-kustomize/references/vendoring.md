# Vendor upstream manifests with Bazel

Use `repo-external-dependency` to check approval, reuse existing pins and
record upstream provenance and licensing. Use `repo-bazel` for build changes.
Keep the download and checked-in output in the reverse-domain package
under `third_party/`.

## Pin each input

Keep the release version and each file's `integrity` in the package's
`include.MODULE.bazel`. See the two `http_file` declarations in
`third_party/io_controlplane_flux_operator/include.MODULE.bazel`.
Both URLs use the same version, and each file has its own checksum.

Declare one `http_file` per file with a distinct repository name, an
immutable HTTPS URL, a verified SHA-256 SRI `integrity` and the filename
in `downloaded_file_path`. Check the release against the publisher's
checksums. For bundled releases, use `http_archive` and expose the required
files from the pinned archive.

Register new module fragments with `bazel run //tools/bazel_module:update`.
For Bzlmod changes run `bazel mod deps --lockfile_mode=update` and inspect
the lockfile diff.

## Update tracked files

In `BUILD.bazel`, map each checked-in output path to its Bazel input.
An `http_file` named `io_controlplane_flux_operator_manifests` exposes
the downloaded file at `@io_controlplane_flux_operator_manifests//file`.

```starlark
load("@aspect_bazel_lib//lib:write_source_files.bzl", "write_source_files")

write_source_files(
    name = "update",
    files = {
        "LICENSE": "@io_controlplane_flux_operator_license//file",
        "install.yaml": "@io_controlplane_flux_operator_manifests//file",
    },
)
```

Use `:update` and the generated `:update_tests` suite even for a single
file. Adding another entry to `files` extends both commands.

```sh
bazel run //third_party/io_controlplane_flux_operator:update
bazel test //third_party/io_controlplane_flux_operator:update_tests
```

## Expose a local base

List only Kubernetes resources in the package's `kustomization.yaml`.
For Flux Operator the license stays alongside the manifest.

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - install.yaml
```

Follow upstream references recursively. Vendor every dependency, including
components pinned to Git commits. Use an upstream Kustomization only if all
its inputs resolve locally. Otherwise create a wrapper that preserves its
transformations and references the vendored files and directories directly.

Render the local base from the repository root.

```sh
bazel run //tools/kubectl -- kustomize "$PWD/third_party/io_controlplane_flux_operator"
```

Commit the unchanged upstream files, pin, updater and local base together.
Keep mirror image digests, namespace overrides and patches in the first-party
overlay under `projects/kustomization/`. Render that overlay offline too.

## Refresh a release

Update the pin, rerun the updater and review the upstream and rendered
diffs separately. Check for new dependencies, bundled credentials, CRDs
and permission changes before committing. Repeat the updater to confirm
stable output. Run the freshness suite and each consuming overlay's checks.
Do not hand-edit the snapshot or rely on the Bazel cache at reconciliation.
