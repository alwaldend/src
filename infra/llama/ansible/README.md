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

Run the playbook when the service can restart. It configures two slots sharing
one model and verifies the 262144-token context per slot and the UI.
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

Open the rental's `https_url` with its Vault web login after verifying the
[Vast certificate](../../../projects/tf_modules/vastai_instance/README.md#certificates).

The development workstation's Codex profile is installed through the
[dev Ansible package](../../dev/ansible/README.md#llama-codex-profile). The
llama package provides its runtime `//infra/llama:codex` target.
