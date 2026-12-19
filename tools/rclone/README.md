---
title: Rclone
description: Read pinned files from a mount and publish Bazel outputs to named rclone remotes
---

Repository bucket keys mirror the checkout under `src/`. For example,
a target in `//projects/example` publishing `v1/example.txt` writes
`src/projects/example/v1/example.txt`. The declaring package determines
the directory even when the input label belongs to another package.

## Read from a mount

Use Bazel's `http_file` repository rule in the consuming component's
`include.MODULE.bazel`. The repository bucket uses `/srv/repo-bucket`
on managed development and CI hosts. Substitute the absolute mount path
for another backend. Regenerate the [root module](../bazel_module/README.md)
when adding an include.

```starlark
http_file = use_repo_rule("@bazel_tools//tools/build_defs/repo:http.bzl", "http_file")
http_file(
    name = "example_input",
    urls = ["file:///srv/repo-bucket/src/projects/example/v1/example.txt"],
    downloaded_file_path = "example.txt",
    sha256 = "13550350a8681c84c861aac2e5b440161c2b33a3e4f302ac680ca5b686de48de",
)
```

Bazel needs the mount only when fetching uncached bytes. The host handles
read authentication. No storage credentials are needed by Bazel. Prefer
immutable paths and update the digest when adopting new content. Restrict
access to caches and outputs because they can retain private files.

## Publish a file

Declare an optional upload beside its source in `projects/example/BUILD.bazel`.
Reuse the project's AL configuration and bucket credentials. The example
shows the underlying declarations for the `src_projects_example` AppRole.
Its storage account needs write access to `src/projects/example/` and
permission to use the bucket's encryption key.

The publishing package also needs Bazel visibility to the shared AL
targets. For a new project, follow the `credential_consumers` pattern in
`//projects/x_profile_cleaner`. Include just the publishing package in
that group and reference it from the applicable `transitive_consumers`
groups in `//tools` and `//infra`. This grants build visibility only.

```starlark
load("@bazel_skylib//rules:write_file.bzl", "write_file")
load("//infra:al_config.bzl", "infra_rclone_config", "infra_yc_bucket_auth")
load("//projects/al:defs.bzl", "al_vault_auth")
load("//tools/rclone:defs.bzl", "repo_bucket_upload")

al_vault_auth(
    name = "auth",
    approle = "src_projects_example",
    extends = "//tools/al:auth",
)

infra_yc_bucket_auth(
    name = "bucket_auth",
    labels = {"storage": "publish"},
    path = "yandex.cloud/org1/folders/src-projects-example/account_static_key",
)

infra_rclone_config(
    name = "rclone_config",
    labels = {"storage": "publish"},
)

write_file(
    name = "payload",
    out = "example.txt",
    content = ["example", ""],
)

repo_bucket_upload(
    name = "publish",
    src = ":payload",
    configs = [":auth", ":bucket_auth", ":rclone_config", "//tools/al:config"],
    path = "v1/example.txt",
)

filegroup(
    name = "input",
    srcs = ["@example_input//file"],
)
```

`bazel build //projects/example:publish` prepares the command without writing.
`bazel run //projects/example:publish` uses the [pinned client](../../third_party/org_rclone_rclone/README.md)
to run [rclone copyto](https://rclone.org/commands/rclone_copyto/).
It can overwrite the destination, even before any download. Use a single
file and a relative path without empty, `.` or `..` components.

## Authentication

Every upload requires a nonempty `configs` list. If the project already
has an `:al` target that selects its own AppRole and includes the base AL
configuration, use `configs = [":al", ":bucket_auth", ":rclone_config"]`.

At run time AL authenticates with the project AppRole, reads its storage
credentials from Vault and creates a temporary rclone configuration.
Bucket and KMS grants are managed separately. The read-only mount gives
no upload privileges.

For other destinations, `rclone_upload` accepts the full remote-relative
path, the project's AL `configs`, `plugin_labels` and injected `remote`
name. It adds no repository prefix. See
`//tools/rclone/test:publish` for an example that uses AL to configure
an in-memory remote. Run that target to exercise an upload without Vault
or a local rclone configuration.
