---
title: Development host deployment
description: One deployment for both development hosts
---

```sh
bazel run //infra/dev/ansible
bazel run //infra/dev/ansible -- --limit secure1.dev.alwaldend.com
```

One invocation runs both host-specific plays using the `src_infra_dev` AppRole.
Workstation storage and services apply only to dev1; secure1 runs the Forgejo
worker and its build prerequisites.

Enable or reconcile only the secure worker and its build prerequisites with:

```sh
bazel run //infra/dev/ansible -- --limit secure1.dev.alwaldend.com --tags forgejo_runner
```

The deployment identity needs its exact-path read grant for the existing worker
record before initial deployment. The runner role preserves existing local
credentials. Proxy configuration additionally needs an exact read of
`secrets/alwaldend.com/vault1/approles/src_infra_threexui/http_proxies` by
`src_infra_dev`; the controller injects only the selected `t3code` password.
Apply the checked-in Vault policy through its owning workflow before deploying
the worker. Proxy credentials remain in the mode-0640 runner configuration;
the systemd transport units contain no credentials. Inspect the service with the
packaged SSH target:

```sh
bazel run //infra/dev:ssh.secure1 -- 'systemctl is-active forgejo-runner.service'
```

The workstation's managed known_hosts trusts secure1 certificates through the
canonical repository server CA and pins dev1's public host key. The dev1 key
was verified from its local host filesystem and strict SSH handshake during
the deployment; host-key checking remains enabled through hostname cutover.

Run `bazel test //infra/dev/ansible:ansible.syntax` for offline validation.

Terraform publishes the cache device and capacity to the development AppRole's
`runner_cache` Vault record. The normal wrapper reads it into
`DEV_RUNNER_CACHE_METADATA`; secure1 group variables decode its `device` and
`size` fields. Apply VM provisioning before deployment so this record exists.
No output command or caller-supplied cache arguments are needed. The cache tasks
reject missing/invalid metadata, boot
positions, capacity mismatches, partitions, incompatible filesystems and mounts
used elsewhere before creating ext4 without forcing an overwrite. The filesystem
is mounted by UUID at `/var/cache/bazel`; the worker requires it before startup.
Ansible has no XO lookup executable, API request or authentication.

The action cache uses its private `disk_cache` directory with 700-GiB garbage
collection. Bazel output bases remain local. The guest receives no SMB credential
or network-filesystem client. Apply storage and the VM disk in the order in the
[provisioning guide](../tf_setup/README.md). Verify
live encryption, mount identity, write access and a repeated Bazel action only
after separately authorized deployment.

To install or reconcile only the pinned standalone fj binary on the current
dev1 host, run `bazel run //infra/dev/ansible:fj_install`. It uses the same
packaged playbook's `fj` tasks with a local connection and privilege escalation
disabled, independently of the Vault/SSH deployment wrapper. `-- --list-tasks`
and `-- --syntax-check` inspect this selection without installing it.

## Nix on dev1

The `nix` tag stages Fedora's [rootless Nix packages](https://fedoraproject.org/wiki/Changes/Nix_package_tool)
on Silverblue. To select just this task locally on dev1, run:

```sh
bazel run //infra/dev/ansible:ansible_bin -- --inventory inventory.yaml \
  playbook_dev1.yaml --limit dev1.dev.alwaldend.com --connection local --tags nix
```

Inspect the pending deployment with `rpm-ostree status`. After the next
reboot, check `nix --version` and `nix-build --version`. Use the modern
`nix` CLI for builds. Fedora supplies legacy command names for tools
that check for them, but stateful legacy commands require a system
`/nix` store. The workstation uses a per-user store.

## Bazel account settings

Run `bazel run //infra/dev/ansible -- --tags bazelrc` to update only the
workstation and Forgejo runner account settings. The `bazel` tag also
selects tool installation and workstation cache storage.

## Repository bucket

Provision the [repository bucket](../../repo_bucket/README.md) first.
Both plays fetch the shared reader from Vault as `src_infra_dev` and install
`/etc/repo-bucket.conf` with mode `0400` for the managed build account.
The `repo` alias points to the bucket root. Bazel supplies the pinned rclone
binary. Reconcile both hosts after rotating the key. On provisioned hosts,
select this configuration with `bazel run //infra/dev/ansible -- --tags repo_bucket`.

**Credential access.** Root and every process running as the workstation
build user or the Forgejo worker on secure1 can read and copy the static S3
key. This includes every CI job on that worker. A copied key can list and
read the entire bucket from another machine until revoked. Only run trusted
jobs there. Removing the file or revoking Vault access leaves existing keys
valid. Follow the [rotation procedure](../../repo_bucket/README.md#provisioning-order)
and keep project writer credentials separate.

Older revisions with uncached `file://` pins
need local repository overrides for assets moved to SRI directories.

## MLflow Codex profile

Install `~/.codex-mlflow` for the managed dev1 user with:

```sh
bazel run //infra/dev/ansible -- --limit dev1.dev.alwaldend.com --tags codex_mlflow
```

Store an MLflow access token as the `token` field at
`alwaldend.com/vault1/approles/src_infra_dev/codex_mlflow` in the `secrets` KV
mount. Use an MLflow account with permission to invoke the selected endpoint.
Codex reads the token through the dev1 user's Vault login and the development
AppRole. The profile uses the workstation's site-local HTTPS route to MLflow.

The default model is the `openai-sol` endpoint alias. Enable that endpoint
through the [gateway Terraform workflow](../../mlflow/tf/README.md) before
using the profile. Start a fresh session with:

```sh
CODEX_HOME="$HOME/.codex-mlflow" codex
```

In T3 Code, select `/var/home/simeonwarrenbot/.codex-mlflow` as the
**CODEX_HOME path** for a separate Codex provider and start a new thread.
If selecting a custom model, use the MLflow endpoint alias.

## Llama Codex profile

After the [rental workflow](../../llama/tf_setup/README.md) publishes the
observed HTTPS endpoint to Vault, install the profile on dev1 with:

```sh
bazel run //infra/dev/ansible:codex_llama
```

The controller uses the dev AppRole for SSH and the llama AppRole to read the
rental URL and web login. If the certificate requires an additional trust root,
set `LLAMA_PROFILE_CA_CERTIFICATE` to an absolute path on dev1 to the verified
CA PEM before installation.

The play checks that the public `/v1/models` route requires Basic
authentication, discovers the model, and installs `~/.codex-llama` for the
managed dev1 user. Codex uses the server's reported active context window and
starts compacting at 85% of that window. This provider allows 20 minutes
between stream events while the rental processes long prompts.
In T3 Code, add a separate manually configured Codex
provider. Set **CODEX_HOME path** to the profile directory and **Binary path**
to its `run-codex` executable. Add the configured `model` from `config.toml` as
a custom model if needed, then start a new thread.

The launcher runs `//infra/llama:codex` from dev1's managed repository
checkout. The dev1 account needs its existing Vault login with access to the
llama AppRole. Codex receives the Basic header through its process environment.
Reinstall the profile after a rental or model change. The previously tested llama.cpp
b13019 build discards namespaced tools on `/v1/responses`.

## vLLM Codex profile

Start a [tool-capable rental](../../vllm/tf_setup/README.md#tool-calling-for-codex).
On dev1, keep its SSH tunnel open on `127.0.0.1:8000`. Verify that the
forward belongs to your rental before sending any prompts. The loopback
endpoint has no API password and is reachable by other local users.

Install the profile for the managed dev1 account, then start a fresh session
on dev1.

```sh
bazel run //infra/dev/ansible:codex_vllm
CODEX_HOME="$HOME/.codex-vllm" codex
```

In T3 Code, use a separate Codex provider with the absolute path to
`~/.codex-vllm` as its **CODEX_HOME path**. The playbook reads one model ID
and context length from `/v1/models`. Reinstall after changing the model.
Model discovery alone cannot verify streamed `/v1/responses` or tool calls.

Codex can attach images with `--image` for a vision-capable model. To
generate images, audio or video, call the corresponding Omni API with an
external client such as `curl`. A diffusion-only model cannot drive Codex.
