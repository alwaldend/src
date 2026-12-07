---
title: Llama.cpp browser UI installation
---

Ansible installs the checksum-pinned upstream b13019 browser UI on the
running Vast rental. The playbook transfers the packaged archive, configures
llama.cpp to serve it, and restarts the llama service when needed. Use the
b13019 image documented by the [rental root](../tf_setup/README.md).

Get the SSH host and port from `ssh_forward_command` or the authenticated
Vast.ai instance record. Follow the [Vast rental SSH verification
procedure](../../image_gen/ansible/README.md#verify-the-rental-ssh-host-key).
Use the registered SSH identity and a verified `known_hosts` file.

Run the installation when the service can restart. The playbook checks the
local UI and model health before returning.

```sh
export LLAMA_SSH_HOST=PROVIDER_REPORTED_HOST
export LLAMA_SSH_PORT=PROVIDER_REPORTED_PORT
export LLAMA_KNOWN_HOSTS="$PWD/out/TASK/known_hosts"
bazel run //infra/llama/ansible:ansible
```

Open the rental's `https_url` with its Vault web login after verifying the
[Vast certificate](../../../projects/tf_modules/vastai_instance/README.md#certificates).

The development workstation's Codex profile is installed through the
[dev Ansible package](../../dev/ansible/README.md#llama-codex-profile). The
llama package provides its runtime `//infra/llama:codex` target.
