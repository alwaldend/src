---
title: HyperFrames
description: Author and render HTML video compositions
---

[HyperFrames](https://github.com/heygen-com/hyperframes) creates and renders
HTML video compositions. Bazel runs the CLI pinned by the
[tools pnpm workspace](../js/README.md). This launcher disables usage reporting,
release checks, and automatic skill installation during `init`.

```sh
bazel run //tools/hyperframes -- --version
bazel run //tools/hyperframes -- lint /absolute/path/to/composition
bazel run //tools/hyperframes -- render /absolute/path/to/composition --format webm --output /absolute/path/to/video.webm
```

Local rendering needs `ffmpeg` and `ffprobe` on `PATH` and a compatible Chromium
browser. MP4 output also requires an H.264 encoder. Set `HYPERFRAMES_BROWSER_PATH`
to use a specific browser executable.
See the [upstream CLI reference](https://hyperframes.heygen.com/packages/cli)
for composition structure, preview, and rendering options.

The [repo-hyperframes skill](skills/repo-hyperframes/SKILL.md) loads the
upstream skill bundle on demand.
