---
title: Rclone
description: Read pinned files from a mount and publish Bazel outputs to named rclone remotes
---

Repository bucket keys mirror the checkout under `src/`. For example,
a target in `//projects/example` publishing `v1/example.txt` writes
`src/projects/example/v1/example.txt/example.<sha256>.txt`. The uploader
computes the full SHA-256 with `sha256sum` and inserts it before the last
extension. Keep nested paths and publish changes under new hashes.
The declaring package determines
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
    urls = ["file:///srv/repo-bucket/src/projects/example/v1/example.txt/example.13550350a8681c84c861aac2e5b440161c2b33a3e4f302ac680ca5b686de48de.txt"],
    downloaded_file_path = "example.txt",
    sha256 = "13550350a8681c84c861aac2e5b440161c2b33a3e4f302ac680ca5b686de48de",
)
```

Bazel needs the mount only when fetching uncached bytes. The host handles
read authentication. No storage credentials are needed by Bazel. Prefer
immutable paths and update the digest when adopting new content. Restrict
access to caches and outputs because they can retain private files.

When consumers need the original relative paths, use `bucket_files` from
`//tools/rclone:assets.bzl` in the consuming BUILD file. Map each output
path to its `@repository//file` label. Reference the output directly to
build one file, or use the group name to build all of them. Files appear
under `bazel-bin/<package>/`. Source globs cannot see generated files.

## Try a local revision

Use a temporary repository with the same `//file` target as `http_file`.
For example, run these commands from the repository root with a local
Blender scene. Edit the copy under `$local_repo/file/` and repeat the
build with the same flag to try each change.

```sh
local_repo="$(mktemp -d)"
mkdir "$local_repo/file"
touch "$local_repo/REPO.bazel"
cp "$HOME/scenes.blend" "$local_repo/file/scenes.blend"
echo 'filegroup(name = "file", srcs = ["scenes.blend"], visibility = ["//visibility:public"])' > "$local_repo/file/BUILD.bazel"
bazel build --override_repository=asset_data_blender_scenes="$local_repo" //data/blender:scenes
```

The override bypasses the download and checksum for that repository only.
Use it on any consuming build or test. Omit the flag to restore the pin.
Keep experiments local and publish only the revision you want to share.

## Publish a file

Run the owning project's `:upload` target with a local file. Relative input
paths start at your working directory. The destination defaults to the
filename. Use `--path` for a nested destination or a different filename.

```sh
bazel run //data/blender:upload -- /tmp/scenes.blend
bazel run //projects/comfyui_tools:upload -- /tmp/edited.jpg --path evals/plush_petting/reference.jpg
```

The command takes a temporary snapshot, hashes it and publishes it under
the declaring package. On success, copy the printed `sha256` and `urls`
fields into the consuming `http_file` declaration. Build the consuming
target to verify the new pin. The read-only mount may need a few minutes
to refresh. Uploading the same key again fails because the request requires
`If-None-Match: *`. Use a [local override](#try-a-local-revision) for experiments.

## Enable a project writer

Declare the command at the root of the project's
[approved prefix](../../infra/repo_bucket/README.md#project-uploads).

```starlark
load("//tools/rclone:defs.bzl", "repo_bucket")

repo_bucket(
    name = "upload",
    approle = "src_repo_writer_blender",
)
```

The macro configures AL to authenticate with the named project AppRole,
read its writer key from Vault and supply a temporary configuration to
the [pinned rclone client](../../third_party/org_rclone_rclone/README.md).
`bazel build` prepares the command without authenticating or uploading.
The bucket and KMS grants are managed separately. If the project needs
visibility to AL infrastructure, add only the publishing package to
`//tools/rclone:writer_packages`.

For a fixed build output, `repo_bucket_upload` accepts a single `src`
label, a package-relative `path` and the project's AL `configs`.
For other remotes, `rclone_upload` accepts the full remote-relative
path without a repository prefix. See `//tools/rclone/test:publish` and
`//tools/rclone/test:local` for offline examples using an in-memory remote.
