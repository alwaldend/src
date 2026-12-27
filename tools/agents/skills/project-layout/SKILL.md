---
name: project-layout
description: >-
  Choose a repository owner and source role before creating or moving files,
  adding a project, or deciding a directory layout in any tree.
---

# Place source and artifacts

## Choose the owner

Start with the actual consumers and the nearest component README. Keep code,
docs, tests, skills and metadata with the narrowest owner that can maintain
them together. Add a named project only when no existing owner fits.

| Intended use                                                              | Where to start                                                                   |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| Product or reusable project                                               | [projects/](../../../../projects/README.md)                                      |
| Library or asset shared across production applications in this repository | [internal/](../../../../internal/README.md)                                      |
| Developer automation, build rules or toolchains                           | [tools/](../../../../tools/README.md)                                            |
| Infrastructure definitions and deployment stages                          | [infra/](../../../../infra/README.md) and `repo-infra`                           |
| User-specific code or infrastructure                                      | [users/](../../../../users/README.md)                                            |
| Repository data and documentation assets                                  | [data/](../../../../data/README.md)                                              |
| External software, downloads and pins                                     | [third_party/](../../../../third_party/README.md) and `repo-external-dependency` |

Keep a single project's implementation in its own `internal/`. The root
`internal/` tree can supply shared runtime dependencies to production
applications. The `tools/` tree is for build and development use.

A common file type alone does not justify a shared project. For example, keep
a product skill in that product's `skills/` directory. Only cross-product
procedures without a narrower owner belong in `tools/agents/skills/`.
Keep each skill intact and follow `bazel-rules-skill` for registration.

## Choose a role within the project

Distinguish maintained inputs from generated outputs before scaffolding.
For example, keep an upstream schema snapshot and handwritten integration
with their owner. Leave a generated client in Bazel outputs unless the
owning workflow requires checked-in files.

Choose only the directories the project needs, relative to its own root.

- `cmd/<command>` for executable entry points
- `internal/<tree>` for implementation details, even below another role
- `pkg/<library>` for deliberately reusable code
- `api/`, `docs/`, `assets/` and `skills/` for their respective content
- `test/` for separately maintained suites or support, with ordinary unit
  tests beside their source where customary

Follow ecosystem-required layouts and use `repo-infra` to select the
component stage for infrastructure. For example, place integration test
support under `infra/forgejo/test/`. Keep new commands in `cmd/server`
and implementation in `internal/parser`. Avoid language-only layers such as
`main/go/` and never introduce `private/` for implementation details.

For first-party Bazel rules, prefer `tools/<name>/defs.bzl`. Use `repo-bazel`
for graph changes and standalone releases. Use `bazel-nested-module` only
when development needs an independent workspace.

## Complete onboarding or a move

Every new first-party project under `projects/` needs a landing page, even
for repository-only use. Follow [repo-hugo](../repo-hugo/SKILL.md#add-a-project-landing-page)
for registration, inventory regeneration and rendered-page verification.
A README alone is insufficient. Adding files or generated outputs to an
existing project does not trigger new project onboarding.

Leave unrelated legacy paths alone. When moving source, adopt the current
roles and update consumers. Check paths outside the build graph, including
bind mounts, entry points and development reloaders. Resolve each path from
its consumer's working directory, exercise the workflow where possible and
report any unverified behavior.

## Choose artifact storage

Store durable repository binaries in the repository bucket under immutable
SHA-256 keys. Use the owner's [upload target](../../../../tools/rclone/README.md#publish-a-file)
and keep the [pin](../../../../tools/rclone/README.md#read-from-the-repository-bucket)
with its consumer. Keep bucket symlinks out of Git. Git LFS is disabled by
default. Limit exceptions to specific paths with a documented need that
bucket downloads cannot meet.

Keep intermediates in task-local scratch. If workers must exchange them
through the bucket, use a unique run prefix and arrange authorized cleanup
of only that run's objects on success and failure. Without cleanup, keep
intermediates local.
