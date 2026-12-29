---
title: Llama.cpp
date: 2026-12-06
description: Authenticated Vast.ai rental for long-context text generation
---

This component provisions one verified Vast.ai GPU rental for llama.cpp. The
[deployment configuration](deployment.json) defines the model profiles and
selects the default. One [Ubuntu worker](image/README.md)
serves every profile on a 48 GB-class GPU. It includes the pinned llama.cpp
server, CUDA libraries and matching writing UI. Only the selected model and
its optional companions download on the rental.

| Profile                      | Slots | Tokens per slot | Local disk | Hourly ceiling |
| ---------------------------- | ----- | --------------- | ---------- | -------------- |
| `atomicchat-qwen4` (default) | 2     | 262144          | 100 GB     | USD 1          |
| `atomicchat-qwen4-q8`        | 1     | 262144          | 100 GB     | USD 1          |
| DeepSeek                     | 1     | 262144          | 350 GB     | USD 1.05       |
| Other                        | 2     | 262144          | 100 GB     | USD 1          |

Retrieve the web login from Vault before
connecting. Traefik verifies HTTP Basic credentials locally for the writing UI
at `/` and the OpenAI-compatible API under `/v1`. Both use the rental's
`https_url`. SSH forwarding is also available.

[![Browser and Codex requests reach llama-server through Traefik. Terraform delivers TLS over verified SSH. Vast.ai pulls the worker image from Docker Hub. The entrypoint and llama-server fetch model files from Hugging Face.](docs/assets/architecture.svg)](docs/assets/architecture.svg)

Arrows point from the component initiating an action to its target. Solid
arrows trace client requests and the launch of Codex by T3 Code. Dotted arrows
show setup, credential delivery, process supervision and model downloads.

The [AppRole stage](approle/README.md) owns the deployment identity. The
[rental stage](tf_setup/README.md) uses its own Vault-backed Terraform state.
Terraform installs a Vault-issued IP certificate over verified SSH and records
the HTTPS URL in Vault. The llama Codex launch
target retrieves the Basic login at runtime. The
[dev1 profile](../dev/ansible/README.md#llama-codex-profile) uses that target.

See [model selection](tf_setup/README.md#model-selection) to choose a GGUF for
the rental.

## DeepSeek on the 48 GB rental

The [seven `IQ2_XXS` shards](https://huggingface.co/AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF)
total about 249 GB. The [Engram lookup table](https://huggingface.co/AtomicChat/DeepSeek-V4.1-Flash-1214-GSQ-RCO-GGUF)
alone accounts for 110.6 GB. llama.cpp maps the table from disk and reads
only the rows it needs. Frequently used pages can stay in host RAM.

[![DeepSeek on a 48 GB RTX PRO 5000. Engram rows and routed experts come from host RAM. Decoding reuses experts in a 28 GiB GPU cache. Large prompt batches upload the experts they use.](docs/assets/deepseek.svg)](docs/assets/deepseek.svg)

Arrows follow the data. The startup arrow summarizes how llama.cpp loads
attention weights and shared experts from disk through host memory to the GPU.
During decoding, it copies a routed expert from host RAM only on a
[GPU cache miss](https://github.com/ggml-org/llama.cpp/blob/b13528/docs/moe-cache.md).
Large prompt batches upload the experts they use, so long prompts benefit
less from the cache. On the previously tested rental, the GPU
also holds the KV cache for one 262144-token slot and compute buffers.

The DeepSeek profile uses 12 CPU threads, a 28 GiB GPU expert cache and
a physical batch of 2048. Keep the RAM prompt cache disabled to avoid
copying long prompts into host memory at compaction. The previous rental
used about 124 GiB of anonymous memory. Check the memory limit and generation
speed on each new host. A healthy API alone does not confirm GPU expert caching.
For deliberate reasoning, send `"chat_template_kwargs": {"enable_thinking": true}`.
