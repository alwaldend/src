## Context

HyperFrames already uses local FFmpeg. Its staging step assumes that every asset shares the entry point's physical source directory, which excludes generated files.

## Decisions

Pass input and output options as ordered argument lists around a single declared input. Invoke FFmpeg directly in the conversion action. Use the existing AL command runner for interactive use.

Resolve asset destinations relative to the HTML entry point using Bazel's short paths. Read each file from its execution path. Preserve the existing restriction to files under the composition directory.

## Risks / Trade-offs

FFmpeg codecs vary by host. Keep conversions local and out of shared caches. Exercise the path from two distinct input frames through a generated sheet to pixels in the final video.
