## Why

Media compositions need frame sheets and audio conversions before rendering. Per-project scripts leave Bazel unaware of the input files, conversion settings and resulting assets.

## What Changes

- Expose the local FFmpeg command and a sandboxed single-input conversion rule.
- Let HyperFrames stage generated assets at the paths used by the composition.

## Capabilities

- `ffmpeg-conversion` covers converting declared inputs and consuming the resulting files in a render.

## Impact

The build uses the same local FFmpeg installation as HyperFrames. Production packages retain their own conversion settings.
