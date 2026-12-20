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
Supervisor-managed service in the Vast llama.cpp image. Supply the verified
controller-side archives `llama_vast_archive` and `llama_vast_ui_archive`, and
a versioned `llama_vast_runtime_dir`. The role checks CUDA detection before
selecting the server in `llama_vast_launcher`. Set
`llama_vast_slots` to select the number of concurrent requests (default 1).
`llama_vast_context_size` sets the context per slot (default 262144 tokens).
The role multiplies these values to set the server's total context.
For a launcher that already uses `--cpu-moe`, supply `llama_vast_moe`
with `repository`, `threads`, `moe_cache_mib`, `cache_ram_mib`, `ubatch_size`
and `reasoning`. The thread count limits CPU workers. The two cache sizes
in MiB control the GPU expert cache and host prompt cache respectively.
Zero disables the corresponding cache. The physical batch size controls how many prompt tokens llama.cpp
can process at once. Set the reasoning default to `"on"`, `"off"` or `"auto"`.
These settings apply only when the running repository matches. Set
`llama_vast_restart_moe` for one run to reload a matching service if the
GPU expert cache did not activate despite unchanged arguments.

Supply `llama_vast_projector` with `repository`, `url`, `sha256`, and `path`
to enable vision for a matching model repository. Its optional
`image_max_tokens` sets the per-image token limit. Supply `llama_vast_lora`
with the same fields to install a checksum-verified adapter and verify its
path and scale through `/lora-adapters`. The `context` tag selects
model configuration, readiness checks, and recovery without installing the UI.
