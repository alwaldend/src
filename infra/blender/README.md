---
title: Blender
date: 2026-12-23
description: Headless Blender rendering over SSH on a Vast.ai GPU
---

Rent one verified datacenter GPU with at least 32 GiB of VRAM. The
[Ubuntu image](image/README.md) includes Blender and its runtime. Copy the
scene and its assets to the host, run Cycles over SSH and download the result
before releasing the rental.

For initial setup, follow the [Vault rollout](approle/README.md). For each
render, follow the [rental workflow](tf_setup/README.md).
