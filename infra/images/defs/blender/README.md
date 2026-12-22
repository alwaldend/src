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

| Command                                                   | Purpose                                                        |
| --------------------------------------------------------- | -------------------------------------------------------------- |
| `bazel build //infra/images/defs/blender:image`           | Build the OCI layout on the shared Ubuntu 24.04 base.          |
| `bazel run //infra/images/defs/blender:load`              | Import the versioned image into the local container engine.    |
| `bazel test //infra/images/defs/blender:publication_test` | Compare the built manifest digest with the release inventory.  |
| `bazel run //infra/images/defs/blender:publish`           | Push the pinned manifest to Forgejo using the Images identity. |

For a Vast.ai rental, use the published repository and tag from `images.json`.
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

After changing a pin, rerun the smoke render and review the new digest with
`bazel build //infra/images/defs/blender:image.digest`. Update `images.json`
and run the publication test before publishing.
