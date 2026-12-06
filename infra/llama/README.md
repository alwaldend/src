---
title: Llama.cpp
date: 2026-12-06
description: Authenticated Vast.ai rental for long-context text generation
---

This component provisions one verified Vast.ai GPU rental for llama.cpp. It
defaults to the public AtomicChat Qwen4 35B A3B AD-Q5_K_M GGUF and one 128K-token
session. The rental uses a 48 GB-class GPU, 100 GB of local disk, and the shared
module's hourly price ceiling. The writing UI and OpenAI-compatible API use
HTTPS with a dedicated Vault-managed login. SSH forwarding is also available.

The [AppRole stage](approle/README.md) owns the deployment identity. The
[rental stage](tf_setup/README.md) uses its own Vault-backed Terraform state.
The Vast image starts llama.cpp and loads the public GGUF through its native
loader. Provide a pinned image that supports the model architecture.
