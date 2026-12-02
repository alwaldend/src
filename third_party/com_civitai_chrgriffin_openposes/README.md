---
title: OpenPoses Collection
description: Reusable body poses for image generation
---

ChrGriffin's OpenPoses Collection v2.0 contains 46 poses. Each pose has a
768 × 768 skeleton PNG and a matching JSON file with body keypoints.
The collection has no finger landmarks. The author permits use in commercial
and noncommercial projects. See the [publisher's collection](https://civitai.com/models/22214)
and [version metadata](https://civitai.com/api/v1/model-versions/864685).

From the repository root, build the collection and list the extracted files:

```sh
target=//third_party/com_civitai_chrgriffin_openposes:collection
bazel build "$target"
bazel info output_base
bazel cquery --output=files "$target"
```

The paths are relative to the Bazel output base. In a ComfyUI graph with
a compatible pose adapter, load a PNG at the
skeleton-map input, bypassing pose detection. Use the paired JSON to edit
the joint positions in an editor that accepts OpenPose frame arrays.
