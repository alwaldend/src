---
title: HyperFrames
description: Author and render HTML video compositions
---

[HyperFrames](https://github.com/heygen-com/hyperframes) creates and renders
HTML video compositions. The [tools pnpm workspace](../js/README.md) pins
the CLI. The launcher disables usage reporting, release checks and automatic
skill installation during `init`.

## Build a video

Run a declared target to keep the composition directory clean. Try the
one-second example from the repository root.

```sh
bazel build //tools/hyperframes/test/render:sample
bazel test //tools/hyperframes/test/render:render_test
```

The example writes `bazel-bin/tools/hyperframes/test/render/sample.webm`.
The test decodes the video and checks its frame count and both tiles of a
generated image.
List the manual exports available in the current media checkout with
`bazel query 'kind(hyperframes_render, //projects/media/...)'`. Build an
individual target by its label. The video appears in the corresponding
package directory under `bazel-bin/projects/media/`.

The action copies only declared files into a temporary project inside the
Bazel sandbox. HyperFrames history, browser state and intermediate files stay
there. The action uses the pinned Chrome Headless Shell and needs local
`ffmpeg` and `ffprobe` in `/usr/bin` or `/bin`. WebM uses VP9. MP4 requires
a working H.264 encoder. The action runs locally with network access disabled.

Put the `BUILD.bazel` file beside the composition’s `index.html`. Declare
its assets relative to that directory. Keep alternate cuts in the same package.

```starlark
load("//tools/hyperframes:defs.bzl", "hyperframes_render")

hyperframes_render(
    name = "render",
    src = "index.html",
    assets = glob(["assets/*.png"]),
    fps = "24",
    out = "render.webm",
    tags = ["manual"],
)
```

Keep assets under the directory containing `index.html`. The `assets` list
accepts source files and generated files, including outputs of
[`ffmpeg_convert`](../ffmpeg/README.md). For example, an output named
`assets/frames.png` is available at that path in the staged project.
Use `composition` for an alternate HTML entry in that project and `variables`
for string overrides. The frame rate can be a rational number such as
`30000/1001`.

## Use the interactive CLI

`bazel run` gives the CLI write access to the project path. For local inputs
or ad hoc edits, stage the composition in an ignored directory under `out/`
before running the following commands.

```sh
bazel run //tools/hyperframes -- --version
bazel run //tools/hyperframes -- lint "$PWD/out/scene"
bazel run //tools/hyperframes -- render "$PWD/out/scene" --format webm --output "$PWD/out/scene.webm"
```

Interactive rendering needs `ffmpeg` and `ffprobe` on `PATH` and a compatible
Chromium browser. Set `HYPERFRAMES_BROWSER_PATH` to select the browser.
See the [upstream CLI reference](https://hyperframes.heygen.com/packages/cli)
for preview and authoring options. The
[repo-hyperframes skill](skills/repo-hyperframes/SKILL.md) loads the upstream
skill bundle on demand.
