---
title: Anima Control Apply
description: Pinned ComfyUI control embedder for Anima pose guidance
---

The `installation` target packages the two upstream Python files that
register `AnimaControlApply` and apply the trained control embedder to Anima.
The image-generation Ansible profile installs them under
`custom_nodes/anima_control_lora`. Model weights are selected by the
[workflow registry](../../projects/comfyui_tools/workflows/models.json).
See the [upstream node source](https://huggingface.co/Claquasse/Anima-Control-Pose/tree/8f559771d5a49a02fa03f7df2a05ccb7eecb3a2a/comfyui/anima_control_lora)
and [model card and terms](https://huggingface.co/Claquasse/Anima-Control-Pose).
