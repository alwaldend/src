---
title: Rclone
description: Fetch pinned files with rclone and publish Bazel outputs to named rclone remotes
---

Each `rclone.file` pin supplies a checkout-relative path and a SHA-256
[Subresource Integrity](https://bazel.build/rules/lib/builtins/repository_ctx#download)
value. Bazel verifies the standard padded Base64 value. The uploader and
extension derive the same storage key without parsing file extensions.

```text
src/<path>/<version>/<basename>
```

The version keeps the `sha256-` prefix and uses unpadded Base64URL for the
digest. Replace `+` with `-`, replace `/` with `_` and drop the final `=`.
This keeps the version in one directory and preserves the original filename.
For example, publishing `v1/example.txt` from `//projects/example` creates
`src/projects/example/v1/example.txt/<version>/example.txt`. The declaring
package determines the path even when another package owns the input.

## Read from the repository bucket

Declare the path and integrity value printed by the upload target in the
consumer's `include.MODULE.bazel`. Import each repository with `use_repo`.
Regenerate the [root module](../bazel_module/README.md) when adding an include.

```starlark
rclone = use_extension("//tools/rclone:extensions.bzl", "rclone")
rclone.file(
    name = "example_input",
    path = "projects/example/v1/example.txt",
    integrity = "sha256-E1UDUKhoHITIYarC5bRAFhwrM6Pk8wKsaAyltobeSN4=",
)
use_repo(rclone, "example_input")
```

The extension derives the bucket key from `path` and `integrity`. Keep `path`
relative to the checkout root, including the project directory. When the
file changes at the same path, update only `integrity`.

Building `@example_input//file` first looks up the digest in Bazel's download
cache. On a miss, the repository rule runs the pinned Linux x86-64 rclone
client to copy just that key from `repo:`. Bazel verifies the temporary file
against the digest and caches the bytes. The file keeps its original name.
Unused pins, cache hits and ordinary build actions need no storage access.
Bazel fetches again if both the repository and cached download are evicted.
Protect caches and build outputs because they can retain private files.

[Managed hosts](../../infra/dev/ansible/README.md#repository-bucket) provide
`/etc/repo-bucket.conf`. Every process running as the build account can read
the S3 reader key. For another host or a local test, pass
`--repo_env=REPO_BUCKET_CONFIG=/absolute/path/to/rclone.conf`. Set the
`repo` remote to the bucket root. For example, to use a local directory
containing `src/`, supply this config outside the source tree.

```ini
[repo]
type = alias
remote = /absolute/path/to/fixture
```

When consumers need the original relative paths, use `bucket_files` from
`//tools/rclone:assets.bzl` in the consuming BUILD file. Map each output
path to its `@repository//file` label. Reference the output directly to
build one file, or use the group name to build all of them. Files appear
under `bazel-bin/<package>/`. Source globs cannot see generated files.

## Pin a collection

Use one JSON file in the consuming Bazel package. Its `integrity` object
maps paths relative to that package to the SRI values printed by the uploader.
For example, `data/guide/files.json` can pin a chapter with

```json
{
  "integrity": {
    "winter/en.md": "sha256-E1UDUKhoHITIYarC5bRAFhwrM6Pk8wKsaAyltobeSN4="
  }
}
```

Register the manifest in `data/guide/include.MODULE.bazel`.

```starlark
rclone = use_extension("//tools/rclone:extensions.bzl", "rclone")
rclone.manifest(
    name = "guide_files",
    src = "//data/guide:files.json",
)
use_repo(rclone, "guide_files")
```

The index exports `FILES`, a dictionary from relative paths to lazy file
labels. Loading it reads metadata only. In `data/guide/BUILD.bazel`, use

```starlark
load("@guide_files//:files.bzl", "FILES")
load("//tools/rclone:assets.bzl", "bucket_files")

bucket_files(
    name = "chapters",
    files = FILES,
)
```

Building `//data/guide:winter/en.md` fetches only the selected object.
Its logical path is `data/guide/winter/en.md`. Each file uses the same
versioned storage keys and digest checks as an individual `rclone.file`.

## Try a local revision

Use a temporary repository with the same `//file` target as `rclone.file`.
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

The command takes a temporary snapshot, computes its SRI with OpenSSL and
Base64, and publishes it under the declaring package. On success, copy the
printed `path` and `integrity` fields into the consuming `rclone.file`
declaration. Build the consuming target to verify the new pin. Uploading
the same key again fails because the request requires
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
