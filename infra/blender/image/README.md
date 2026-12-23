---
title: Blender image
description: Headless Blender rendering on Linux AMD64 GPU workers
---

## Try a render

With Podman installed, run the following command from the repository root.

```sh
bazel run //infra/blender/image:smoke
```

Podman runs the image Bazel just built with networking disabled. Cycles
renders the factory scene on the CPU and saves `out/blender/frame.png`.
This requires neither a registry login nor a GPU.

## Use the image

| Command                                             | Purpose                                                       |
| --------------------------------------------------- | ------------------------------------------------------------- |
| `bazel build //infra/blender/image:image`           | Build the OCI layout on the shared Ubuntu 24.04 base.         |
| `bazel run //infra/blender/image:load`              | Load the image with every configured tag.                     |
| `bazel test //infra/blender/image:publication_test` | Check the generated inventory against the Bazel image digest. |
| `bazel run //infra/blender/image:publish`           | Publish the Forgejo tags.                                     |
| `bazel run //infra/blender/image:publish_dockerhub` | Publish the Docker Hub tags.                                  |

For a Vast.ai rental, follow the [SSH rendering workflow](../tf_setup/README.md).

## Update the image

Blender comes from the repository toolchain. The `:runtime` target selects
libraries from the [shared Ubuntu lock](../../images/README.md#ubuntu-packages).
Add new runtime dependencies to the `tars` list in the Blender BUILD file.

After rebuilding, rerun the smoke render and publication test. Bazel reads
the new digest from the image layout for both registries. Edit `images.json`
only when changing the tags. To inspect the tags and digest together, run
`bazel build //infra/blender/image:publish_inventory` and read
`bazel-bin/infra/blender/image/publish_inventory.json`.
