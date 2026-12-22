---
title: Blender
description: Headless Blender rendering on Linux AMD64 GPU workers
---

## Try a render

With Podman installed, run the following command from the repository root.

```sh
bazel run //infra/images/defs/blender:smoke
```

Podman runs the image Bazel just built with networking disabled. Cycles
renders the factory scene on the CPU and saves `out/blender/frame.png`.
This requires neither a registry login nor a GPU.

## Use the image

| Command                                                   | Purpose                                                       |
| --------------------------------------------------------- | ------------------------------------------------------------- |
| `bazel build //infra/images/defs/blender:image`           | Build the OCI layout on the shared Ubuntu 24.04 base.         |
| `bazel run //infra/images/defs/blender:load`              | Load the image with every configured tag.                     |
| `bazel test //infra/images/defs/blender:publication_test` | Check the generated inventory against the Bazel image digest. |
| `bazel run //infra/images/defs/blender:publish`           | Publish the Forgejo tags.                                     |
| `bazel run //infra/images/defs/blender:publish_dockerhub` | Publish the Docker Hub tags.                                  |

For a Vast.ai rental, use the public Docker Hub tag from `images.json`.
Select SSH mode on an NVIDIA host with OptiX support. The image adds
`/opt/blender` to `PATH`. If SSH resets the search path, use the absolute
executable path. Copy the scene and its assets to the worker and run this
command in the scene directory.

```sh
/opt/blender/blender -b scene.blend -E CYCLES -o //frame_#### -F PNG -f 1 -- --cycles-device OPTIX
```

Retrieve `frame_0001.png` before releasing the rental.

## Update the image

Blender comes from the repository toolchain. The `:runtime` target selects
libraries from the [shared Ubuntu lock](../../README.md#ubuntu-packages).
Add new runtime dependencies to the `tars` list in the Blender BUILD file.

After rebuilding, rerun the smoke render and publication test. Bazel reads
the new digest from the image layout for both registries. Edit `images.json`
only when changing the tags. To inspect the tags and digest together, run
`bazel build //infra/images/defs/blender:publish_inventory` and read
`bazel-bin/infra/images/defs/blender/publish_inventory.json`.
