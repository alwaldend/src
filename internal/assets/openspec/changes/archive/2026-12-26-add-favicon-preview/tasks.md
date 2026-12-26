## 1. Showcase

- [x] 1.1 Build the showcase in shared assets from the canonical SVG.
- [x] 1.2 Verify the generated samples and check the dependency boundary.

The generated HTML matches the previous site-built preview byte for byte.
A Bazel dependency query found no path from the showcase to the Hugo site.

## Archive review

The preview command renders the S8 favicon at six sizes on dark, light and
white circular backgrounds. The recorded build matched the old preview.
