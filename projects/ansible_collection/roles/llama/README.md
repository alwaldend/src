---
title: llama.cpp
---

The default entry point installs caller-supplied, Bazel-verified llama.cpp and
CUDA archives on Linux x86-64, verifies and stages a GGUF, and manages a
loopback-only systemd server.
The caller owns archive pins and packaging, driver provisioning, and GPU/image
requirements. No runtime archive or model is downloaded by this role.

Supply `llama_archive_src`, `llama_cuda_archive_src`, an absolute controller-side
`llama_model_src`, and `llama_model_sha256`. Both runtime archives must have one
top-level directory; extraction strips that level and places the libraries
beside llama-server. The role verifies shared-library resolution and CUDA device
discovery before starting inference. It creates a separate non-login account,
keeps the runtime administrator-owned, and makes the model group-readable.

Changed inputs notify a restart; readiness follows pending restarts. Repeated
unarchive comparison repairs interrupted extraction and preserves unchanged
installations. The role contains no Codex provider or Responses bridge logic.

## Vast runtime

The `vast` task, default, and handler entry points configure an existing
Supervisor-managed service in the Vast llama.cpp image. The caller supplies
`llama_vast_ui_archive`, a controller-side archive for the browser UI. Set
`llama_vast_slots` to select the number of concurrent requests (default 1).
`llama_vast_context_size` sets the context per slot (default 262144 tokens).
The role multiplies these values to set the server's total context.
Supply `llama_vast_projector` with `repository`, `url`, `sha256`, and `path`
to enable vision for a matching model repository. Supply `llama_vast_lora`
with the same fields to install a checksum-verified adapter and verify its
path and scale through `/lora-adapters`. The `context` tag selects
model configuration, readiness checks, and recovery without installing the UI.
