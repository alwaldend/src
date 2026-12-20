---
title: Llama.cpp rental
---

The [shared Vast.ai module](../../../projects/tf_modules/vastai_instance/README.md)
selects one verified datacenter GPU with at least 47 GiB of VRAM and 100 GB of
disk by default. Its default hourly ceiling is USD 1 including requested disk. The
selected Vast image starts one llama.cpp session at 262144 tokens and downloads
the selected GGUF on first boot. `TF_VAR_model` and `TF_VAR_context_size` apply
to that bootstrap. The [Ansible playbook](../ansible/README.md) manages the running
context.

## Model selection

The `model_profile` field in [deployment.json](../deployment.json) selects the
default from `model_profiles`. Each profile defines a Hugging Face `repository`
and can specify `quantization`. Omitting `quantization` lets llama.cpp select
its default. Set `TF_VAR_model` to a profile name or a public Hugging Face
repository identifier with an optional quantization suffix.

Set `TF_VAR_model=deepseek` to select AtomicChat's
[DeepSeek V4.1 Flash 1214 Uncensored](https://huggingface.co/AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF)
`IQ2_XXS` build (about 249 GB across seven shards). This repository gets
350 GB of disk and a USD 1.05 hourly ceiling, including when selected directly
with any quantization. Transfer charges are separate.

Set `TF_VAR_context_size=65536` for DeepSeek's initial boot and keep that
Terraform value for the rental lifecycle. The initial server uses CPU
experts. Run the [Ansible playbook](../ansible/README.md) to configure
one 262144-token slot, enable the GPU expert cache and disable the RAM
prompt cache without replacing the rental.

Set `TF_VAR_model=muse-glimmer` to run the
[AtomicChat Muse Glimmer 1.5 30B Uncensored](https://huggingface.co/AtomicChat/Muse-Glimmer-1.5-30B-Uncensored-GGUF)
`Q4_K_M` model. The GGUF includes the edit and needs no separate LoRA.
Run the [Ansible playbook](../ansible/README.md) to enable image input.

To use Kujira Qwen4 35B A3B CHiPS Abliterated, select `kujira-qwen4`. Its
`UD-Q4_K_M` quantization downloads as two GGUF shards totaling about 35.2 GB.
See the [Hugging Face model card](https://huggingface.co/Kujira/Qwen4-35B-A3B-CHiPS-Abliterated-GGUF#files).

```sh
export TF_VAR_model=kujira-qwen4
```

Set `TF_VAR_model=obliteratus-qwen4` to select the publisher's 35.5 GB
`Q4_K_M` GGUF. See the [OBLITERATUS GGUF files](https://huggingface.co/OBLITERATUS/Qwen4-35B-A3B-OBLITERATED/tree/main/gguf).

Use the same model selection for the rental lifecycle commands below. Selecting
a different model for an existing rental changes the startup script and requires
instance replacement.

## Credentials

Deploy the [llama AppRole](../approle/README.md) and reconcile its
[Vault rental membership and delivery policy](../../vastai/approle/README.md#membership-changes).
Then apply the [Vast.ai team root](../../vastai/alwaldend/README.md) to create the
dedicated llama key and deliver it to the component's Vault namespace.

The key is injected into Terraform and stays off the rental. SSH uses the
public key registered with [the Vast.ai account](../../vastai/tf/README.md).

## Rent and connect

Set `TF_VAR_image` to a pinned `vastai/llama-cpp` base with the native launcher
and CUDA 12 libraries. Keep the same inputs for lifecycle operations. Changing
the image or startup script replaces an existing rental. Run the
[Ansible playbook](../ansible/README.md) to install or upgrade the pinned
server and UI without replacing the rental.

Set `TF_VAR_gpu_name='RTX PRO 5000'` to select the 48 GB Blackwell GPU model.
Terraform still requires a verified datacenter offer within the hourly ceiling.

```sh
export TF_VAR_image=vastai/llama-cpp:b13171-mix-036ab38-cuda-12.9
bazel run //infra/llama/tf_setup:tf.plan
bazel run //infra/llama/tf_setup:tf.rent
bazel run //infra/llama/tf_setup:tf.refresh
bazel run //infra/llama/tf_setup:tf.output
```

Review each interactive plan before applying. Refresh after the instance
boots to obtain `https_url`. If the URL was unavailable during the initial
apply, run the normal `tf.rent` apply again with the same inputs and review its
plan to publish the URL to the component's Vault `endpoint` entry. The
refresh-only operation updates Terraform state and outputs. A normal apply
reconciles the Vault entry. Verify the
[Vast instance certificate](../../../projects/tf_modules/vastai_instance/README.md#certificates)
before signing in. Retrieve the generated HTTP Basic login from Vault at
`credentials_path`. The API is under `/v1`, and `/health` reports readiness after
model loading. Run the [Ansible installation](../ansible/README.md) to serve the
browser UI at `https_url`.

For SSH forwarding, verify the instance's host key before running
`ssh_forward_command`, then open the returned `local_url`.

Use `bazel run //infra/llama/tf_setup:tf.release` to review and release the
rental once you have saved any outputs you need. Release also deletes the
managed Vault web login.
The release also deletes the endpoint record.

## Offline validation

```sh
bazel test //infra/llama/tf_setup:all //infra/llama/approle:all
```
