# Vendor upstream manifests with Bazel

Use `repo-external-dependency` to check approval, reuse existing pins and
record upstream provenance and licensing. Use `repo-bazel` for build changes.
Keep the download and checked-in output in the reverse-domain package
under `third_party/`.

## Pin and materialize

1. In `include.MODULE.bazel`, use Bazel's `http_file` for release YAML.
   Pin an immutable HTTPS URL and verified SHA-256 SRI `integrity`.
   Set `downloaded_file_path` to the YAML filename. For bundled releases,
   use `http_archive` and expose the required files from the pinned archive.
2. Register a new module fragment with `bazel run //tools/bazel_module:update`.
   For Bzlmod changes run `bazel mod deps --lockfile_mode=update` and
   inspect the lockfile diff.
3. Use `write_source_file` in the package's `BUILD.bazel` to materialize
   the verified input. For example, with an `http_file` named
   `org_example_controller` use the following target.

```starlark
load("@aspect_bazel_lib//lib:write_source_files.bzl", "write_source_file")

write_source_file(
    name = "update",
    in_file = "@org_example_controller//file",
    out_file = "install.yaml",
)
```

4. Run the updater, inspect its output and test freshness. Substitute
   the actual package name.

```sh
bazel run //third_party/org_example_controller:update
bazel test //third_party/org_example_controller:update_test
```

5. Follow the upstream references recursively. Vendor every dependency,
   including any component pinned to a Git commit. Use the upstream
   `kustomization.yaml` only if all its inputs resolve locally. Otherwise
   create a local wrapper that uses the vendored files and directories
   directly and preserves the upstream transformations. Do not reference
   a directory whose Kustomization still fetches remote inputs.
6. Check in the verified YAML, pin, updater and local base together.
   Keep project changes in the first-party overlay. Render the complete
   overlay offline to verify that the checked-in tree is sufficient.

## Refresh a release

Update the pin, rerun the updater and review the upstream and rendered
diffs separately. Check for new dependencies, bundled credentials, CRDs
and permission changes before committing. Repeat the updater to confirm
stable output. Run the freshness test and each consuming overlay's checks.
Do not hand-edit the snapshot or rely on the Bazel cache at reconciliation.
