---
name: repo-external-dependency
description: Add or upgrade external software consumed by this monorepo with reproducible pins. Use for third_party packages, Bzlmod dependencies or repositories, downloaded binaries or archives, OCI images, and language dependency manifests or locks. Use repo-bazel to package first-party releases.
---

# Manage external dependencies

## Decide whether a new dependency is necessary

`AGENTS.md` owns approval scope: creating or registering a first-party nested module is not adding external
software and requires no separate dependency approval within an authorized task.
A first-party release may redeclare dependencies already present in this
repository at their existing pins in its project-owned release manifest. Apply the
approval procedure below only when introducing genuinely new external software,
not merely a new module boundary or another declaration of an existing pin.

New external dependencies are strongly discouraged. Before searching for one,
inspect existing repository code, standard libraries, manifests, lockfiles,
and locally available dependencies. Prefer an existing option that meets the
requirements; a missing preferred API alone does not justify another library.

If a new dependency is necessary, prepare a proposal naming the exact package,
explaining why existing options are insufficient, and describing maintenance
and supply-chain costs. Ask the user for explicit approval of that dependency
before installing, vendoring, declaring, or adding it to source or build
configuration. General authorization to implement a feature or fix a bug is
not approval to add a dependency.

## Select an upgrade version

When upgrading an existing dependency, prefer the latest stable upstream
release. Verify the current release through the primary registry or publisher,
check repository toolchain and consumer compatibility, and pin that exact
version. Do not choose an older release merely because it is the first version
with the required API. If compatibility or another concrete constraint requires
an older release, document the reason and the version selected. Prereleases
require a task-specific reason.

## Place the dependency

Read the consumer's README and Bazel declarations. Follow `al-bazel` for
execution and add `repo-bazel` when changing the build graph.

For the root workspace, put simple archive, Git download and release binary
definitions in [third_party/](../../../../third_party/README.md). Use a
reverse-domain, underscore-separated package name identifying the upstream
owner and artifact. Use that same name for the external repository. Keep
pins, locks, upstream links and dependency targets together. First-party
wrappers and consumer configuration stay with their owning component.

For an independent development workspace with its own `MODULE.bazel`, keep
dependency definitions and examples inside that workspace so they build
without the enclosing repository. See `bazel-nested-module` for integration.

## Choose the mechanism

Inspect the closest existing dependency of the same kind. If an upstream
manifest already pins the source, use its owning lock workflow. For Android
Repo, generate and check in the lock from the pinned release manifest.
Avoid duplicating the project's commit in a Bazel repository rule.

- BCR modules use `bazel_dep` in the owning module or include.
- Standalone release binaries use `rules_binary_toolchain` and a checked-in
  `binary_toolchain.json`.
- Use `http_archive` or `http_file` for upstream archives or files with an
  immutable HTTPS URL and verified checksum. Prefer these over Git LFS.
  Follow `project-layout` for repository-owned artifact storage.
- Avoid `git_override`. Bazel needs the overridden module's `MODULE.bazel`
  during module resolution, so even unrelated builds can require a Git fetch.
- For Git sources whose build dependencies you already provide, declare
  `git_repository` through `use_repo_rule` and pin the full commit ID.
  Enable `init_submodules` when needed. Use `build_file` to supply BUILD
  targets if required. Fetching is on demand with or without it.
- OCI artifacts use the repository's `rules_oci` pattern and an immutable digest.
- Language packages use the owning manifest and lockfile workflow.

Check for indirect consumers. A shared module extension that reads a lockfile
from a Git checkout can trigger a fetch for unrelated targets. Git checkouts
bypass Bazel's download cache, but Bazel can reuse the resulting repository.
To investigate unexpected fetches, build an unrelated target with a fresh
output base, inspect which repositories appeared, then build the consumer
and repeat with `--nofetch`.

## Add a standalone release binary

For a root workspace release binary consumed through a Bazel toolchain, create a package
such as `third_party/com_github_owner_tool/` with the following files.

1. `binary_toolchain.json` is the lock and the source of truth for archives:
   - `toolchains[].name` and every `binaries[].name` must be valid Starlark
     identifiers (letters, digits, underscores; no hyphens). The rule derives
     target names such as `{name}_binary` and `{name}_toolchain` from them, so
     a hyphenated name breaks analysis.
   - `integrity` is the SRI form `sha256-<base64>` of the SHA-256 digest, not
     the hex digest. Convert hex to base64 before pasting it into the lock.
   - Put execution-platform constraints in each archive's `toolchain` key, and
     point `binaries[].path` at the extracted file inside the archive
     `output` directory.
2. `include.MODULE.bazel` calls the `binary_toolchain_extension` with
   `lock = "//third_party/com_github_owner_tool:binary_toolchain.json"` and
   `toolchains_map = {"<name>": "com_github_owner_tool"}`, then
   registers the created repository and calls `use_repo`. Keep the underscore
   name here identical to the lock's toolchain name.
3. `BUILD.bazel` aliases the generated
   `@com_github_owner_tool//:<name>_binary` under a user-facing target
   with `visibility = ["//:__subpackages__"]`; the alias may be hyphenated
   even though the generated targets are not.
4. `README.md` links the upstream release repository.

Then regenerate the root `MODULE.bazel` with
`bazel run //tools/bazel_module:update`, and run
`bazel mod deps --lockfile_mode=update` to reconcile the module lock.
The archive contract lives in the package `binary_toolchain.json`, so adding
or changing an archive normally does not change the module lock. Verify the
pin by building and running the alias, for example
`bazel run //third_party/com_github_owner_tool:<alias> -- --version`,
before handing off.

## Preserve reproducibility

- Pin an immutable release, commit, or digest and use the primary publisher's
  HTTPS endpoint. Do not depend on moving branches, tags such as `latest`, or
  unverified mirrors.
- Require SRI integrity for downloads. Prefer a publisher-provided checksum or
  signature and verify it independently before adding the lock entry.
- Fetch only the platforms the repository consumes. In
  `binary_toolchain.json`, put execution constraints under `toolchain`, not the
  obsolete `rules` key.
- For a dedicated `third_party/` package, add upstream links in `README.md`, a
  least-privilege BUILD alias and an `include.MODULE.bazel` fragment. Regenerate
  the root include with `bazel run //tools/bazel_module:update`.
- Never commit downloaded binaries, package-manager caches, or generated
  credentials.

## Update and validate

Update generated locks only through their owning workflow. For root Bzlmod
changes, run:

```sh
bazel mod deps --lockfile_mode=update
```

Review the lockfile diff for unrelated resolution changes. Then query and build
the dependency package and its narrowest consumer, followed by:

```sh
bazel test //:buildifier_test
```
