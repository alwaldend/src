---
title: Llama.cpp rental
---

The [shared Vast.ai offer module](../../../projects/tf_modules/vastai_offer/README.md)
selects one verified datacenter GPU with at least 47 GiB of VRAM and 100 GB of
disk by default. Its default hourly ceiling is USD 1 including requested disk.
This root rents the selected offer directly with `vastai_instance.llama`,
uses Entrypoint mode and publishes TCP ports 22 and 7860. The
[Ubuntu worker](../image/README.md) starts the selected GGUF
at boot. `TF_VAR_context_size` controls tokens per slot and defaults to 262144.
The default AtomicChat Qwen4 profile uses two slots, its F16 projector and
the v6 repair LoRA at full scale. The launcher verifies checksums before
using cached or newly downloaded companions.

## Model selection

The `model_profile` field in [deployment.json](../deployment.json) selects the
default from `model_profiles` and `model_variants`. Each base profile defines
a Hugging Face `repository` and can specify `quantization`. Omitting
`quantization` lets llama.cpp select its default. Each variant names its
base in `profile` and overrides individual settings. Direct repository
selections inherit the base profile's `disk_gb`, `max_hourly_price`, `slots`
and `args` even when the caller selects another quantization.
Set `TF_VAR_model` to a profile name or a public Hugging Face
repository identifier with an optional quantization suffix.

Set `TF_VAR_model=atomicchat-qwen4-q8` for one 262144-token session with
[AtomicChat Qwen4 Q8_0](https://huggingface.co/AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF).
This variant inherits the F16 projector and v6 repair LoRA from the two-slot
`atomicchat-qwen4` default. Passing the repository with a `:Q8_0` suffix
keeps the base profile's two slots.

Set `TF_VAR_model=deepseek` to select AtomicChat's
[DeepSeek V4.1 Flash 1214 Uncensored](https://huggingface.co/AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF)
`IQ2_XXS` build (about 249 GB across seven shards). This repository gets
350 GB of disk and a USD 1.05 hourly ceiling, including when selected directly
with any quantization. Transfer charges are separate.

DeepSeek starts with one slot, a 28 GiB GPU expert cache and the RAM
prompt cache disabled.

Set `TF_VAR_model=muse-glimmer` to run the
[AtomicChat Muse Glimmer 1.5 30B Uncensored](https://huggingface.co/AtomicChat/Muse-Glimmer-1.5-30B-Uncensored-GGUF)
`Q4_K_M` model. The GGUF includes the edit and needs no separate LoRA.
The worker loads the BF16 projector and limits each image to 4096 tokens.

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

Publish the [worker](../image/README.md) before renting. Use a release that
supports `LLAMA_BOOT`. The previous SSH-mode worker cannot read this input.
Vast.ai supplies the registered account key through `SSH_PUBLIC_KEY`.
The worker requires one valid key. Its private key stays on the client.
Terraform selects the Docker Hub tag in the worker release configuration.
Use `TF_VAR_image` to select an alternative published release or digest in
the same Docker Hub or Forgejo repository. Keep inputs stable for all
lifecycle operations. Changing the image or startup settings replaces the
rental. Save outputs before replacement.

Set `TF_VAR_gpu_name='RTX PRO 5000'` to select the 48 GB Blackwell GPU model.
Terraform still requires a verified datacenter offer within the hourly ceiling.

```sh
bazel run //infra/llama/tf_setup:tf.plan
bazel run //infra/llama/tf_setup:tf.rent
bazel run //infra/llama/tf_setup:tf.output
```

Review the interactive plan. The provider waits up to ten minutes for the
public IPv4 address and mapped HTTPS port. Terraform also checks for the
mapped SSH port before issuing a certificate. A timeout or missing port leaves
the paid contract in state and blocks certificate issuance. Inspect the
existing rental before retrying with the same inputs.

## TLS and SSH delivery

Install the [Alwaldend CA](../../../data/ssl/alwaldend.com/README.md) on clients.
Terraform requests a 24-hour server certificate with the public IP as its SAN.
The private key is sensitive and retained in Vault-backed Terraform state.
The deployment host needs OpenSSH, the corresponding private key, and a
verified host key for the rental public IP and mapped port for `22/tcp`.

OpenSSH retries connection failures. A failed transfer leaves the paid rental
in state. If the host key is missing or has changed, compare its Ed25519
fingerprint with the worker's startup log in the Vast.ai console. Pin the
verified key in `~/.ssh/known_hosts` under `[host]:port` for a nonstandard
port. Rerun `tf.rent` with the same inputs and check that the plan keeps the
existing instance. Use `timeout --foreground` when bounding an interactive
apply so Terraform can read the approval.

Terraform renders the [Traefik configuration](traefik.yaml.tftpl) with the
certificate chain, private key and bcrypt login. SSH streams it as a single
JSON line. The remote shell requires the final newline before writing a
mode-0600 file and atomically renaming it into place.
Terraform publishes the endpoint only after installation succeeds.

For longer rentals, run `tf.rent` again during the final hour of certificate
validity. Renewal requires a normal apply. Traefik watches for changes to the
configuration and reloads the certificate without restarting llama.cpp.
A refresh alone cannot install a replacement. Verify the certificate against
the Alwaldend CA before sending credentials.

Retrieve the generated Basic login from Vault at `credentials_path`. The API
is under `/v1`. Traefik checks `/health` on loopback. Model loading can
outlast the apply.
After startup, use `/props`, `/v1/models` and `/lora-adapters` to inspect
the active modalities, context and adapters.
Inspect the instance logs in Vast.ai if startup stalls.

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
