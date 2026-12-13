---
title: FFmpeg
description: Convert media files in Bazel builds
---

Use `ffmpeg_convert` to produce a single file from a declared input. For example,
place this target beside a composition to turn 28 frames of a video into a
seven-column PNG sheet.

```starlark
load("//tools/ffmpeg:defs.bzl", "ffmpeg_convert")

ffmpeg_convert(
    name = "console_sheet",
    src = "console.mp4",
    out = "assets/console.png",
    output_args = ["-vf", "fps=25,scale=540:300,tile=7x4", "-frames:v", "1"],
    tags = ["manual"],
)
```

Pass each option and value as separate strings. The rule inserts
`-i <src>` between `input_args` and `output_args` and appends the output path.
Use `input_args` for options such as `["-ss", "16.25"]` that apply before decoding.
The action runs locally in the Bazel sandbox. It needs an `ffmpeg` executable
with the required codecs on the action's `PATH`. To select a different local
installation, pass `--action_env=PATH=/path/to/ffmpeg/bin:/usr/bin:/bin` to
`bazel build`.

Add `":console_sheet"` to the `assets` of a
[HyperFrames render](../hyperframes/README.md). The composition can reference
`assets/console.png` directly. Bazel builds the sheet before rendering and
keeps both outputs under `bazel-bin`. Run the self-contained example with
`bazel test //tools/hyperframes/test/render:render_test`. It converts two
frames and checks their colors in the rendered video.

For an interactive command, run `bazel run //tools/ffmpeg -- -version`.
This uses FFmpeg from the host's `PATH`. Supply absolute paths for local
files and write temporary output under `out/`.
