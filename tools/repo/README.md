---
title: repo
description: Fetch multi-project Git trees from Android Repo manifests
statuses:
  - active
---

The `repo` extension uses the pinned [Android Repo](https://gerrit.googlesource.com/git-repo/)
client, Git and Python 3 on Linux. Use only trusted manifests. Updating a
lock contacts the manifest remote. Fetching the checkout also contacts the
project remotes and can require substantial disk space.

## Declare a checkout

Use a native Repo manifest containing a remote and one `submanifest` with
a full Git commit ID. Give the child a single directory as its path.
Repo resolves the child in a temporary Git checkout. An `include` can
reference a file within the same manifest repository. A `submanifest` can
reference a different repository.

[GrapheneBook](../../projects/graphenebook/README.md) uses the following inputs with additional checkout options:

```starlark
repo = use_extension("//tools/repo:extensions.bzl", "repo")

repo.from_file(
    name = "grapheneos",
    lock = "//projects/graphenebook:repo.lock.xml",
    manifest = "//projects/graphenebook:repo.xml",
)

use_repo(repo, "grapheneos", "grapheneos_lock")
```

The generated `@grapheneos_lock//:repo.lock.xml` contains the child projects
relative to the child root. Each project must have an explicit lowercase
commit ID. Generation removes fallback revisions, the optional superproject
and the child path prefix. It preserves project paths, links and copies.
By default all projects are included. Set `default-groups` on the
`submanifest` to select projects at lock generation time. For example,
`default-groups="name:kernel_common-6.18"` selects just that project.

Declare a lock target in the consuming BUILD file.

```starlark
load("//tools/repo:defs.bzl", "repo_lock")

repo_lock(
    name = "repo_lock",
    src = "@grapheneos_lock//:repo.lock.xml",
    tags = ["manual"],
)
```

Build `:repo_lock` to resolve the XML without editing the workspace. Run
`:repo_lock.update` to write the checked-in lock and test `:repo_lock_test`
to compare it with the resolved XML. If the file has a different name,
set `out` to its package-relative path and use the same file for `lock`
in the extension.

The optional `tags` apply to the lock, updater and freshness checks.
Use `manual` to skip manifest resolution in wildcard builds and tests.

The checkout refuses a stale lock before syncing. It verifies all synced
project revisions, removes Git and Repo metadata, and exposes the input lock
as `manifest.xml`. Set `build_file` to define targets under `checkout/`.
By default the BUILD file goes at the repository root. Set
`build_file_project` to a locked project path such as `common` to replace
that project's BUILD file at `checkout/common/BUILD.bazel`. The overlay
path and contents then contribute to `checkout.lock`.

The defaults are eight parallel sync jobs and a two-hour timeout per sync
command. Override them with `jobs` and `timeout`. Set `shallow = True` to
request shallow history for pinned revisions. This still checks out every
project in the lock.

Supply `patches` in application order. Repo verifies the original revisions,
then applies each patch with one leading path component stripped. A patch
header such as `a/checkout/src/message` targets `src/message` in the tree.
The exported `manifest.xml` preserves the upstream lock. The generated
`checkout.lock` records that lock, any file overlays and the ordered patch
contents so local actions can track the whole immutable checkout.

## Backport individual files

Use `repo.overlay` alongside `repo.from_file` to add or replace files
inside a locked project. See the [GrapheneBook kernel pins](../../projects/graphenebook/include.MODULE.bazel)
for a working example. Set `name` to the checkout name, `project` to the
project path in the lock and `base_url` to a trusted source at a fixed
revision. Map each project-relative path in `files` to its integrity
string, such as a base64-encoded SHA-256 digest prefixed with `sha256-`.

Bazel appends each path to `base_url`, verifies the download and places
it at the same path under the project. Each destination can appear only
once. Paths must stay within the project and cannot traverse symlinks or
nested projects. Use separate tags for different source revisions. Downloads run
after Repo verifies the checkout and before local patches, so a patch
can adapt an upstream file. The paths and digests enter `checkout.lock`.
When updating the manifest, check whether the project still needs each
overlay.

## Verify

Run `bazel run //tools/repo/test:checkout` to test native submanifest
updates, stale lock rejection and recovery, independent fetches across a
branch advance, links, copies, verified overlays, patch order and unavailable
projects using local Git repositories.
