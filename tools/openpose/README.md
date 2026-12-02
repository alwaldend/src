---
title: OpenPose renderer
description: Render COCO-18 body keypoints as PNG pose references
---

`//tools/openpose` draws a colored skeleton on a black canvas from
OpenPose body keypoints. The PNG can feed the skeleton input of a compatible
Anima or MOSS pose workflow. Rendering runs locally on the CPU.

```sh
bazel run //tools/openpose -- render --input pose.json --output pose.png
```

Paths are relative to the directory you run the command from. To try the
renderer with an existing [OpenPoses reference](../../third_party/com_civitai_chrgriffin_openposes/README.md),
run these commands at the repository root:

```sh
collection=//third_party/com_civitai_chrgriffin_openposes:collection
base=$(bazel info output_base)
pose=$(bazel cquery --output=files "$collection" | grep '/dance_01.json$')
mkdir -p out/openpose
bazel run //tools/openpose -- render \
  --input "$base/$pose" --output out/openpose/dance_01.png
```

## Input

Supply a single frame, either as an object or in a one-element array as in
the OpenPoses collection. The frame contains `canvas_width`, `canvas_height`,
and a `people` array. Each person's `pose_keypoints_2d` holds 18 consecutive
triples of `x, y, confidence`. Coordinates are in pixels with the origin at
the upper left. A confidence of zero marks a missing joint.

Confidence ranges from 0 to 1. The renderer accepts up to 32 people per
frame and 2 MiB of JSON. Canvas dimensions range from 1 to 8192 pixels
per side, with at most 16,777,216 pixels total. Off-canvas limbs are
clipped. Pixel coordinates may range from −16,777,216 to 16,777,216.
Rendering an empty `people` array produces a black canvas. The output
directory must already exist.

| Index      | Body joint                   |
| ---------- | ---------------------------- |
| 0, 1       | Nose, neck                   |
| 2, 3, 4    | Right shoulder, elbow, wrist |
| 5, 6, 7    | Left shoulder, elbow, wrist  |
| 8, 9, 10   | Right hip, knee, ankle       |
| 11, 12, 13 | Left hip, knee, ankle        |
| 14, 15     | Right eye, left eye          |
| 16, 17     | Right ear, left ear          |

Left and right refer to the subject. For a different pose, edit a copy of
the JSON and render it again. The [repo-openpose skill](skills/repo-openpose/SKILL.md)
describes how to edit connected limbs and inspect the result.
