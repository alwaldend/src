---
title: Llama.cpp runtime configuration
---

The playbook calls the [llama role's Vast entry point](../../../projects/ansible_collection/roles/llama/README.md#vast-runtime)
to configure the running rental and install the checksum-pinned upstream
b13019 browser UI. Use the b13019 image documented by the
[rental root](../tf_setup/README.md).

Get the SSH host and port from `ssh_forward_command` or the authenticated
Vast.ai instance record. Follow the [Vast rental SSH verification
procedure](../../image_gen/ansible/README.md#verify-the-rental-ssh-host-key).
Use the registered SSH identity and a verified `known_hosts` file.

Run the playbook when the service can restart. It verifies the slot count,
context per slot and UI. Each slot has 262144 tokens. DeepSeek uses one
slot. Other models use two slots sharing one model.
For the default AtomicChat Qwen4 model it installs the checksum-pinned F16
vision projector and the [v6 repair LoRA](https://huggingface.co/AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF#run-v6-with-the-repair-lora).
It verifies vision and the adapter at scale 1. It restores the previous
startup arguments if the model fails to serve the requested configuration.

```sh
export LLAMA_SSH_HOST=PROVIDER_REPORTED_HOST
export LLAMA_SSH_PORT=PROVIDER_REPORTED_PORT
export LLAMA_KNOWN_HOSTS="$PWD/out/TASK/known_hosts"
bazel run //infra/llama/ansible:ansible
```

Pass `-- --tags context` to apply the model configuration without installing the UI.

The DeepSeek [model profile](../deployment.json) uses 12 CPU threads, a
28 GiB GPU expert cache and a physical batch size of 2048. DeepSeek
answers directly by default. For tasks that benefit from more deliberation,
send `"chat_template_kwargs": {"enable_thinking": true}` in the chat request.
Thinking tokens count toward the output limit and can delay visible text.

These settings were tested with
`IQ2_XXS` on a 48 GB RTX PRO 5000 with a 15.36 CPU quota and 128 GiB
of container RAM. The GPU cache still needs host memory for the experts.
The tested configuration used about 124 GiB of anonymous memory. Check
the container limit on a new rental.

Keep `cache_ram_mib` at zero on this rental. This prevents llama.cpp from
copying a long prompt's state into host RAM when Codex switches prompts for
compaction. The active slot can still reuse a shared prefix. Set
`moe_cache_mib` to zero only to disable the separate GPU expert cache,
which slows down generation.

Verify throughput after a restart. The server can report a healthy slot
even when GPU expert caching did not activate. If memory use and generation
speed confirm that problem, rerun the context play on an idle rental with
`-- --tags context -e llama_vast_restart_moe=true` to reload DeepSeek.

Open the rental's `https_url` with its Vault web login after verifying the
[Vast certificate](../../../projects/tf_modules/vastai_instance/README.md#certificates).

The development workstation's Codex profile is installed through the
[dev Ansible package](../../dev/ansible/README.md#llama-codex-profile). The
llama package provides its runtime `//infra/llama:codex` target.
