---
title: Vast.ai model files
description: Install immutable model files in an application workspace
---

The `alwaldend.main.vastai_model_files` role validates and installs model files
on an existing application host. Set `vastai_model_files_root` to an absolute
workspace path and `vastai_model_files_directories` to a map of model kinds to
relative directories. Select `gguf` for llama.cpp or `safetensors` for ComfyUI
with `vastai_model_files_extension`.

Each entry in `vastai_model_files_models` supplies `kind`, `filename`, and
`url`. Provide a SHA-256 digest in `sha256` or use a URL pinned to a publisher
revision. A caller-supplied Hugging Face token is sent only to Hugging Face and
excluded from redirects and task output. Use `vastai_model_files_notifications`
to notify existing application handlers after a download changes. The caller
owns service settings, readiness checks, and any maintenance coordination.
