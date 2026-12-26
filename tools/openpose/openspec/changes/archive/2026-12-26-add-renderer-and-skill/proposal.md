## Why

The pose collection includes editable body coordinates. After editing a pose,
an agent needs a reproducible way to turn its coordinates into a skeleton
image for a pose-conditioned workflow.

## What Changes

- Add a Bazel-built Go command that renders OpenPose body keypoints to PNG.
- Add the `repo-openpose` skill for editing keypoints and rendering the result.

## Capabilities

### New Capabilities

- `body-pose-rendering` covers rendering a frame and using the repository skill.

## Impact

`tools/openpose` owns the command and skill. The existing OpenPoses collection
provides examples and reference images for verification.
