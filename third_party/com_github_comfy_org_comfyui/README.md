---
title: ComfyUI upstream source
description: Immutable ComfyUI source with a Bazel CPU entry point
---

[ComfyUI v0.43.0](https://github.com/Comfy-Org/ComfyUI/releases/tag/v0.43.0)
is pinned at commit 426f5eea52a7ece1dd599fff4cb6cd1f352ddd24. The archive
integrity is computed from the upstream codeload archive. The BUILD overlay
packages unmodified upstream code and runtime resources; dependencies are owned
by tools/comfyui/uv.lock. Upstream code remains licensed under GPL-3.0.

The [GPU worker](../../infra/comfyui/image/README.md) packages
[ComfyUI v0.44.0](https://github.com/Comfy-Org/ComfyUI/releases/tag/v0.44.0)
from the source archive at commit `2c75dc1b379a59e0880619d029607af5169a62ef`.
Its Python 3.12 GPU dependencies have a separate lock from the CPU tool.
