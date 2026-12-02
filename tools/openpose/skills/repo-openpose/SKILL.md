---
name: repo-openpose
description: >-
  Select a reusable OpenPoses reference, author or edit COCO-18 body keypoints,
  and render a skeleton PNG with the repository's OpenPose CLI. Use for 2D
  pose maps for image conditioning.
---

# Work with OpenPose references

For an existing pose, use the collection's matching PNG directly. To change
it, copy its JSON into the task workspace and edit that copy. The collection
guide explains how to locate both files with Bazel.
[OpenPoses collection](../../../../third_party/com_civitai_chrgriffin_openposes/README.md)

For a new pose, choose the canvas dimensions for the intended composition.
Use one frame with one entry in `people` per figure. Each person's
`pose_keypoints_2d` holds 18 consecutive `x, y, confidence` triples. Use
pixel coordinates with the origin at top left. Use confidence 1 for a joint
you place and `0, 0, 0` for a missing joint. Keep its slot so later joints
retain their identities. The tool guide lists the joint order and accepted
frame formats. [Renderer guide](../../README.md)

Left and right refer to the figure's own limbs. For example, to raise the
figure's left arm, rotate the elbow (joint 6) and wrist (7) around the
shoulder (5). To adjust just the elbow bend, rotate the wrist around the
elbow. Moving connected joints together preserves their projected lengths.

Render the edited JSON from the repository root, using `al-bazel` for the
repository invocation. For example, with an edited frame in `out/openpose/`:

```sh
bazel run //tools/openpose -- render \
  --input "$PWD/out/openpose/pose.json" \
  --output "$PWD/out/openpose/pose.png"
```

Inspect the PNG for left/right placement, limb connections and framing.
Pass the PNG directly to a compatible body-pose adapter's skeleton input.
When the source is a photo, joint detection is a separate step that supplies
the renderer's 2D keypoints.
