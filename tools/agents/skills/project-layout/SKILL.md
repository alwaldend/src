---
name: project-layout
description: >-
  Choose repository paths by project ownership and source role, and complete
  new project onboarding.
  Use before creating or moving source, adding a project, or deciding a
  directory layout anywhere in the repository.
---

# Organize source by role

Apply this policy across the repository, not only under `projects/`.

## Choose the owning project

Identify the narrowest component that genuinely owns the source. A project
root can live under any repository boundary, such as `projects/<project>`,
`tools/<project>`, or `infra/<project>`; do not treat a top-level boundary as
the owner when a narrower component owns the source.

Keep the boundary rules from the root `AGENTS.md` and the nearest `README.md`.
If an owner does not exist, create a named project inside the appropriate
boundary before choosing its internal layout.

Prefer local ownership when it genuinely fits. Store skills, metadata, docs,
and other supporting content in the project that owns the behavior they
support. A product-specific procedure belongs with its product. When the
content is genuinely cross-product or repository-wide, and no narrower project
owns it without contrivance, place it in the appropriate generic project
instead of inventing a local home or stretching an existing one. For skills,
that generic owner is `tools/agents/skills/`.

Do not create a separate project that aggregates unrelated content merely by
type, such as a standalone `skills` project, and do not split one skill across
owners. A shared project is justified only when its members have a common
owner, contract, or consumer, not just a common directory role; that condition
is what distinguishes a generic owner from a by-type aggregator.

## Choose artifact storage

Prefer the repository bucket over Git LFS for durable, repository-owned
artifacts that consumers can access through the mount. Keep the artifact
path and full SHA-256 with the consuming project. Publish each revision at
`src/<directory>/<name>.<ext>/<name>.<sha256>.<ext>`. Preserve nested
directories and insert the hash before the final extension. Never overwrite
a published key. Use the owning project's `:upload` target with a
local file and optional package-relative `--path`. Declare it with
[`repo_bucket`](../../../../tools/rclone/README.md#enable-a-project-writer) and the
project's own AppRole. Copy the printed checksum and URL into the pin.
Git LFS is disabled by default. Only reintroduce it for a documented
operational need that mounted storage and pinned downloads cannot meet.
Limit any exception to the necessary paths. Pin mounted inputs with `http_file` in the
consumer's `include.MODULE.bazel` and use Bazel labels in BUILD targets.
Keep bucket symlinks out of Git. See [local overrides](../../../../tools/rclone/README.md#try-a-local-revision).

Keep intermediate results in local scratch. If workers must exchange them
through the bucket, use a unique run prefix and arrange authorized cleanup
on success and failure. Remove only the objects created by that run. If cleanup
is unavailable, keep intermediates out of the bucket.

## Complete new project onboarding

Every new first-party project under `projects/` MUST include a landing page,
including projects used only within this repository. Use
[repo-hugo](../repo-hugo/SKILL.md) to add project-owned landing content,
register it in the shared site, regenerate the project inventory, and verify
the rendered page and links. A README or repository documentation page does
not replace the landing page. Keep the page accurate about the project's
purpose, status, and limitations; a landing page does not imply a release.

Adding source or generated outputs to an existing owner does not by itself
create a new project. Keep that distinction when deciding the onboarding scope.

## Place third-party dependencies

Simple third-party dependency definitions belong under `third_party/`, including
`http_archive`, Git repository downloads, and `binary_toolchain` release binaries.
Use a reverse-domain, underscore-separated package name that identifies the
upstream owner and artifact, and use the same name for its external repository.
Keep the pin, lock, upstream documentation, and dependency BUILD targets in that
package. First-party wrappers, configuration, and build rules retain their own
component ownership under `tools/` or another appropriate tree.

Standalone Bazel modules with their own `MODULE.bazel` are excluded: keep their
dependency definitions within the standalone module so it can build without
depending on the enclosing repository's main module. This includes their
self-contained examples.

The legacy `tools/rules_*` naming pattern is deprecated. Prefer a regular project
package under `tools/<name>` with `defs.bzl` directly in the package, no `rules_`
name prefix, and no `release.MODULE.bazel` or release-only module machinery.
Existing standalone modules remain for compatibility until migrated.

## Choose a source type

Before generation or scaffolding, distinguish maintained inputs from generated
build outputs and identify the intended consumers. A schema snapshot or
handwritten integration can belong in source while its generated client belongs
in Bazel outputs. Check the owning generator workflow before checking generated
files in. Establish the owner's actual consumers before adding maintained
source or a release surface; generated build outputs do not create a new project.

Place project-owned source at `<project>/<type>/<name-or-tree>`. Choose
`<type>` for the source's role, not its implementation language:

- `cmd/<command>` for executable entry points.
- `internal/<tree>` for implementation that is not a supported consumer
  surface.
- `pkg/<library>` for deliberately reusable implementation.
- `skills/<skill>` for agent skills.
- `api/<name>`, `docs/<name-or-tree>`, `test/<name-or-tree>`, and
  `assets/<name-or-tree>` when those roles are distinct project content.

Use ecosystem-required role directories when the relevant tool mandates a
different spelling or placement. Keep ordinary unit tests beside their source
when that is the language convention; use `test/` for separately owned test
support or suites.

Name every internal implementation directory `internal`, including one nested
below another source type. Never introduce `private` as a directory name for
this purpose.

## Reject language-first layers

Do not add a `main/<language>` layer or another directory whose only purpose
is grouping source by implementation language. For example, prefer
`<project>/cmd/server` over `<project>/main/go/cmd/server` and
`<project>/internal/parser` over `<project>/main/python/parser`.

Existing `main/<language>`, `private`, and other legacy layouts are
grandfathered. They are not precedent for new paths. Do not broaden a focused
change into an unrelated migration; when the task already moves the affected
source, place it in the current role-based layout and update its references.

When moving existing files, check the paths that runtime and development tools
resolve outside the build graph. Resolve each affected bind mount, entry point,
or configuration path from the consumer's actual working directory. Exercise
the affected workflow when available and record which paths you verified when
the full runtime is unavailable.

## Reference the conventions selectively

The official Go guide documents the `cmd` and `internal` roles used here:
[Organizing a Go module](https://go.dev/doc/modules/layout). The
[community project-layout catalog](https://github.com/golang-standards/project-layout)
is explicitly not an official standard. Use it only as a catalog of possible
roles, and copy only the directories the project actually needs.
