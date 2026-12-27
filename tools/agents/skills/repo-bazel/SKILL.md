---
name: repo-bazel
description: >-
  Change the Bazel build graph, including BUILD files, Starlark, Bzlmod,
  Gazelle generation and toolchain wiring. Use al-bazel for invocation,
  setup and affected-test selection.
---

# Change the Bazel build graph

## Inspect before editing

Read the applicable BUILD files and the nearest example. Check the owning
generator before editing generated files. Use `al-bazel` for command execution
and a scoped `bazel query` to resolve uncertain labels or dependencies.
For new or upgraded software follow `repo-external-dependency`.

Inspect `.bazelrc` and its imports before changing flags. Preserve the final
`try-import %workspace%/user.bazelrc` so local overrides remain last.

## Edit targets

- Use ordinary root package labels for first-party rulesets. For example,
  load `//tools/rules_docs/docs:defs.bzl` in this checkout. Use the published
  repository name in standalone consumer examples and release manifests.
- Keep Starlark formatted with buildifier conventions.
- Keep small dictionaries and single-use macro calls in `BUILD.bazel`.
  Extract a local `defs.bzl` for significant reuse or when it makes complex
  construction logic, resource graphs or long templates easier to read.
  Compose small targets and keep shared macros with their owner.
- For AL configuration, follow the [shared configuration](../../../al/README.md)
  and [credential injection procedure](../repo-secrets/SKILL.md#reuse-the-injection-flow).
  Keep explicit resource dependency order when formatting.
- Namespace public Starlark rules, macros, and configuration constructors with
  their owning component prefix: `infra_dns`, `al_terraform_binary_map`, and
  `vault_tf_backend`, for example. Providers use the corresponding CamelCase
  namespace, such as `AlConfigInfo`. Apply this convention when creating or
  renaming an API and update its callers.
- Prefer existing repository macros under `tools/` and `//projects/al:defs.bzl`.
  For infrastructure packages use the [stage table](../repo-infra/SKILL.md#select-the-owning-stage)
  to find the standard package helpers, offline checks and provider rules.
- Keep runtime files in `data`; declaring a file in `srcs` does not necessarily
  make it available to an executed tool.
- Do not use `genrule` or inline shell snippets. Put reusable build logic
  in the owning tools package.
- Preserve least-privilege `visibility` and use package-relative labels when
  that is the surrounding convention. When the same consumer target or package
  must be granted access from several packages, define a named `package_group`
  and grant visibility to that group instead of repeating the same package
  label in every dependent package. Name the group for the capability it
  authorizes, not for a list of unrelated packages.
- When a checked-in generated file must not be rewritten by repo-wide
  formatting (for example, generator-owned JSON with a fixed layout), exclude
  it in `.gitattributes` with `rules-lint-ignored=true`. Verify the exclusion
  with the relevant `//tools/repo_quality` format test before delivery.
- Update dependency lockfiles only through the owning repository workflow. Do
  not mix unrelated generated-file churn into a change.

## Sandbox and network policy

Run every build action inside a Bazel sandbox and without network access.
If an action genuinely needs network access or must disable sandboxing,
document the reason in the owning project's README before enabling it and
prefer the narrowest possible exemption.

## Verify the affected graph

Query generated labels with `bazel query '//path/to/package:*'`. Test and
build the affected packages and consumers, run `bazel test //:buildifier_test`
and inspect representative outputs. Never use a deploy or apply as a check.

If outputs appear stale, trace declared inputs, generator ownership, action
arguments and output paths before rebuilding. Correct the responsible input.
Repeating a no-op edit cannot invalidate an action.

## Package a standalone ruleset

The `rules_*` naming pattern is deprecated; prefer a regular project package
with `defs.bzl` and no release module. Use this release procedure only for
legacy or explicitly requested standalone rulesets. Keep the release module
name and dependencies in the owning project's `release.MODULE.bazel`. Build
and test the project by its root package path.
Use [the archive builder](../../../bzl/README.md) to package the committed
source and translate local labels to the standalone package layout. For
projects with an explicit `release_archive` target, build that target.
Verify the archive by building its public labels from a separate workspace
using the registry manifest and the archive checksum.

## Automate with Go and Bazel

Prefer Bazel-native rules and Go automation exposed through `go_binary`.
Follow `repo-go` for the pinned toolchain and validation. Only introduce
shell scripts or shell-based rules when the task explicitly requires them.
