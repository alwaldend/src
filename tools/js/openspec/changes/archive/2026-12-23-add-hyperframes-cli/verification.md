## CLI

- `bazel run //tools/hyperframes -- --version` reported `0.9.107`.
- The CLI linted a self-contained, one-second static HTML composition with
  zero errors and warnings. Local rendering with Chrome Headless Shell produced
  a WebM file. FFprobe reported VP9, 320 × 180 pixels, 24 video frames, and a
  duration of 1.000 seconds.
- MP4 preflight reported that the host FFmpeg lacks an H.264 encoder. The
  tool README documents that prerequisite and uses WebM in the example.

## Skills

- The discovery generator links `.agents/skills/repo-hyperframes` to its owning skill.
- The on-demand writer reconstructs the complete pinned runtime bundle under
  `out/hyperframes/skills`, including upstream scripts, references, and assets.
- All 343 materialized files matched the upstream archive byte for byte.
