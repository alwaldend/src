---
title: Llama.cpp
date: 2026-12-06
description: Authenticated Vast.ai rental for long-context text generation
---

This component provisions one verified Vast.ai GPU rental for llama.cpp. The
[deployment configuration](deployment.json) defines the model profiles and
selects the default. The rental starts with one slot on a 48 GB-class GPU.
Ansible configures the running model according to its repository.

| Model    | Slots | Tokens per slot | Local disk | Hourly ceiling |
| -------- | ----- | --------------- | ---------- | -------------- |
| DeepSeek | 1     | 262144          | 350 GB     | USD 1.05       |
| Other    | 2     | 262144          | 100 GB     | USD 1          |

Retrieve the web login from Vault before
connecting. Caddy verifies HTTP Basic credentials locally for the writing UI
at `/` and the OpenAI-compatible API under `/v1`. Both use the rental's
`https_url`. SSH forwarding is also available.

[![Llama.cpp architecture showing requests from browsers and from T3 Code via Codex, with Caddy, Vault, Terraform, and Ansible](docs/assets/architecture.svg)](docs/assets/architecture.svg)

The [AppRole stage](approle/README.md) owns the deployment identity. The
[rental stage](tf_setup/README.md) uses its own Vault-backed Terraform state.
The [Ansible stage](ansible/README.md) installs the browser UI and configures
context on the running rental. Terraform records the observed HTTPS URL in
Vault. The llama Codex launch target retrieves the Basic login at runtime. The
[dev1 profile](../dev/ansible/README.md#llama-codex-profile) uses that target.
The [pinned release](../../third_party/com_github_ggml_org_llama_cpp/release.json)
supplies the server and UI for every profile. Terraform provisions the
Vast image. Run Ansible to install the release and enable the selected
model’s runtime settings.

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
less from the cache. On the [tested rental](ansible/README.md), the GPU
also holds the KV cache for one 262144-token slot and compute buffers.
