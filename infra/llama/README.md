---
title: Llama.cpp
date: 2026-12-06
description: Authenticated Vast.ai rental for long-context text generation
---

This component provisions one verified Vast.ai GPU rental for llama.cpp. The
[deployment configuration](deployment.json) defines the model profiles and
selects the default. The rental starts with one slot. Ansible configures
two concurrent slots with 262144 tokens each. The rental uses a 48 GB-class
GPU, 100 GB of local disk, and the shared module's hourly price ceiling.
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
The Vast image starts llama.cpp and loads the public GGUF through its native
loader. Provide a pinned image that supports the model architecture.

See [model selection](tf_setup/README.md#model-selection) to choose a GGUF for
the rental.
