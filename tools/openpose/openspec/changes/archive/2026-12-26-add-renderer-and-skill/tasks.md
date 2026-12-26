## 1. Render body keypoints

- [x] 1.1 Implement the Go CLI and its Bazel target.
- [x] 1.2 Verify the generated images against the paired collection references
      and exercise multi-person input and malformed input.

## 2. Author poses with the repository skill

- [x] 2.1 Package and register `repo-openpose` with pose editing and rendering
      instructions.
- [x] 2.2 Verify skill discovery and validate the package.

The CLI rendered all 46 published frames. For every pair, at least 99.4%
of foreground pixels matched the reference within 47 levels per RGB channel
(foreground is any pixel reaching 32 in any channel in either image).

## Archive review

The COCO-18 PNG renderer and repo-openpose guidance ship with authored and
published pose tests.
