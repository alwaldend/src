---
title: Llama.cpp Vault AppRole
---

This root declares `src_infra_llama` and grants bootstrap access to the
existing Vault administrators. Its web login policy permits deletion of the
login's Vault metadata when the rental is released. It uses the shared Vault
administrative backend.

Review and apply this root before reconciling shared AppRole membership in
[the Vault root](../../vault/tf/README.md). Then follow the [rental setup instructions](../tf_setup/README.md) to provision
the dedicated Vast.ai team key.
