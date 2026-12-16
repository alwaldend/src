---
name: bazel-nested-module
description: >-
  Configure an explicitly requested independent Bazel development workspace
  with its own MODULE.bazel. Use repo-bazel for first-party rulesets and their
  standalone release archives.
---

# Create a nested Bazel module

First-party rulesets in this checkout are root packages. The legacy `rules_*`
naming pattern is deprecated; prefer a regular `tools/<name>` package with
`defs.bzl` and no release module. Use the standalone release procedure in
`repo-bazel` only when consumers need a published module.
Use this procedure only when development also requires an independent Bazel
workspace.

## Create the standalone workspace

`AGENTS.md` owns dependency-approval scope. Creating or registering a first-party nested module is always allowed within
the authorized task; it is not a new external dependency. Reusing dependencies
already present at their repository pins in the module's own manifests and
locks needs no separate approval. Follow `repo-external-dependency` for pinning
and upgrades; its new-dependency approval applies only to genuinely new external
software. Honor an explicit user-selected
project path; the placement defaults below do not override it.

1. Use `project-layout` and the owning tree's README to choose the boundary:
   reusable Bazel rules live at `tools/<module_name>`; standalone product
   modules may live at `projects/<module_name>`. Use an underscore-separated
   module name matching `module(name = ...)`. Add `MODULE.bazel`,
   `MODULE.bazel.lock`, `README.md`, and a root `BUILD.bazel`.
   New modules use `version = "0.0.0"`
   and `bazel_compatibility = [">=8.0.0"]` until release policy requires a
   different value.
2. Symlink `.bazeliskrc` to `../../.bazeliskrc` and `.bazelignore` to
   `../../.bazelignore`. Every nested workspace must inherit the shared
   repository configuration, including the `agent` profile. Use a regular
   `.bazelrc` with one import:
   `import %workspace%/../../tools/bazelrc/bzl_project.bazelrc`.
   The shared wrapper owns the preset, project settings, and final user
   override. Put any required module-specific flags before that import. Do
   not symlink `.bazelrc`, duplicate the wrapper's imports, or copy or
   independently redefine shared settings.
3. Declare only dependencies the module needs. For repository documentation,
   depend on `rules_docs` and load `@rules_docs//docs:defs.bzl`; `rules_docs`
   itself uses the canonical `//docs:defs.bzl` label instead of depending on
   itself. This dependency must remain regular because published BUILD files
   load it. Declare `rules_docs_gazelle` as a development dependency when the
   workspace runs the documentation Gazelle extension. Never copy a fallback
   documentation macro into the nested workspace. A sibling
   `local_path_override` may make an unpublished module usable in this
   checkout, but remove or replace that override when preparing a registry
   release.
4. Give the README the repository's documentation frontmatter. Expose a
   public root `docs_filegroup` with the explicit
   `content/docs/<tree>/<module_name>` prefix matching its owning tree so the
   parent documentation aggregate preserves its destination layout.
5. Add focused `build_test` or analysis tests for the module's public rules.
   Add Go, Gazelle, toolchain, or extension setup only when the implementation
   requires it; follow the closest nested module rather than installing a
   generic template.
6. Keep the module self-contained: never reference the parent repository from
   inside a nested module. Do not use root-workspace labels such as
   `//tools/...` in BUILD files or rule defaults, because they resolve to
   `@<module>//tools/...` under Bzlmod and make reusable modules dependent on
   the parent repository. Use module-internal labels, add a mandatory attr for
   a tool that must be supplied by the consumer, or declare a dependency the
   module owns.

## Integrate it with the parent repository

- Add the nested directory to the root `.bazelignore` so root package
  discovery does not cross workspace boundaries.
- If the parent consumes the module, declare the dependency and any needed
  local override in the consuming component's `include.MODULE.bazel`. Register
  its toolchain there only when the parent uses it.
- Add its external `:docs` target to the owning tree's aggregate, such as
  `//tools:docs` for reusable rules or `//projects:docs` for a product module.
  Exclude the directory from local `subpackages()` expansion. A module under
  `projects/` must also be excluded from `//projects:deploy_heads` unless it
  intentionally provides the required release target. Reusable rules under
  `tools/` do not receive a dedicated landing site merely by being registered.
- Verify workspace discovery through the shared `rules_al/pkg/workspaces`
  implementation. CI and `al-checks` derive membership from `.bazelignore`;
  do not maintain another workspace list or expected command count. A complete
  repository check must build and test every nested module independently.
- Ensure the root `.gitignore` covers the nested workspace's generated
  `bazel-*` convenience symlinks before staging source after a build.
  After renaming a workspace, remove its task-owned convenience symlink with
  the former name before recursive checks; Bazel may traverse that stale name.
- Register any Gazelle language library in the root `gazelle_binary`. Remember
  that root Gazelle ignores nested workspaces; run the plugin against the
  nested repository root as well when it should generate that module's BUILD
  files. Keep development-only Gazelle tooling such as `rules_docs_gazelle`
  out of downstream module graphs with `dev_dependency = True`; do not mark a
  module as development-only when published BUILD files load from it.

## Generate and verify

Update, rather than hand-edit, module locks after dependency changes:

```sh
bazel mod deps --lockfile_mode=update
```

Run that command from every affected workspace root. Then run Gazelle where
needed, review every generated change, and run it a second time to prove the
result is stable. Validate at least:

```sh
bazel test //...
bazel build //...
```

Run those commands inside the new module and run focused parent-repository
checks for its integration, including `bazel test //:buildifier_test`.
Finish with `al-checks` when adding a workspace so the updated
nested-workspace matrix is exercised.
