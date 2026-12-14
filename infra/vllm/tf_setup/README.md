---
title: vLLM-Omni rental
---

Complete the [credential setup](../approle/README.md) and register an
[account SSH key](../../vastai/tf/README.md) before renting.

## Choose a profile

[Deployment configuration](../deployment.json) owns the CUDA image, plugin
version, model settings and offer limits. No environment variables are
required. Each optional selector overrides its own default.

| Model profile             | Purpose                                                  |
| ------------------------- | -------------------------------------------------------- |
| `z-image-turbo` (default) | Generate images with Z-Image Turbo                       |
| `qwen-image-gguf`         | Generate images with a Q4_K_M diffusion transformer      |
| `drama-3`                 | Generate speech with Fish Audio Drama 3                  |
| `minicpm-o`               | Serve MiniCPM-o 4.5 in turn-based mode with tool calling |

The default `48gb` profile requests one verified GPU with at least 47 GiB
VRAM, 100 GB disk and a USD 1 hourly ceiling including disk. The optional
`96gb` profile raises these to 95 GiB, 150 GB and USD 3 per hour. Transfer
charges are additional. Set `gpu_name` in a hardware profile for an exact GPU.

For example, to override both defaults before planning, run:

```sh
export TF_VAR_model_profile=qwen-image-gguf
export TF_VAR_hardware_profile=96gb
```

## Rent and connect

Check the selected model's driver, memory and disk requirements first.

```sh
bazel run //infra/vllm/tf_setup:tf.plan
bazel run //infra/vllm/tf_setup:tf.rent
bazel run //infra/vllm/tf_setup:tf.refresh
bazel run //infra/vllm/tf_setup:tf.output
```

Review each interactive plan. Keep any overrides set throughout the lifecycle.
Changing the model or image replaces the instance. Refresh after SSH is ready,
then run the displayed `ssh_forward_command` in a separate terminal. Verify
the host key before connecting. Only trusted local users should have access
to the unauthenticated forwarded port.

The startup command downloads the model on first use. Check
`/var/log/vast-service.log` over SSH if the API is still unavailable.
With either image profile, request an image through the tunnel.

```sh
curl --fail --silent --show-error http://127.0.0.1:8000/v1/images/generations \
  -H 'Content-Type: application/json' \
  -d '{"prompt":"A lighthouse at dawn","size":"1024x1024","seed":42}' \
  -o response.json
```

The example returns JSON with base64 image data. Closing the tunnel leaves
the rental running. To stop charges, review the destroy plan and confirm
release with `bazel run //infra/vllm/tf_setup:tf.release`. Local instance
files are lost on release.

## Speech with Drama 3

Set `TF_VAR_model_profile=drama-3` before planning. The
[upstream recipe](https://recipes.vllm.ai/fishaudio/drama-3) calls for at
least 48 GB of GPU memory and reports a run on one 80 GB H100. Check the
offer before renting. The image selects the speech pipeline automatically.

With the SSH forward open, save a speech sample as a WAV file.

```sh
curl --fail --silent --show-error http://127.0.0.1:8000/v1/audio/speech \
  -H 'Content-Type: application/json' \
  -d '{"model":"fishaudio/drama-3","input":"The train leaves at noon.","voice":"default","response_format":"wav"}' \
  -o speech.wav
```

## GGUF diffusion weights

The `qwen-image-gguf` profile pairs the public base model with a matching
[GGUF transformer](https://docs.vllm.ai/projects/vllm-omni/en/v0.32.0/user_guide/quantization/gguf/).
The tokenizer, text encoder, scheduler and VAE use the base model.
Only GGUF startup uses the image's `uv` to install the pinned plugin from
PyPI. Installation needs network access and a compatible wheel. A failure
stops startup before serving. Check the log and release the rental if it fails.

## Tool calling for Codex

Select `TF_VAR_model_profile=minicpm-o` before planning. The profile uses
the image's [turn-based deployment](https://github.com/vllm-project/vllm-omni/blob/v0.32.0/vllm_omni/deploy/minicpmo_4_5_turn.yaml)
and the Hermes tool parser. Review the [upstream configuration](https://github.com/vllm-project/vllm-omni/blob/v0.32.0/vllm_omni/deploy/minicpmo_4_5.yaml)
before renting. It enables remote model code and targets a large-memory GPU.

Forward the API on dev1 and follow the
[Codex profile instructions](../../dev/ansible/README.md#vllm-codex-profile).
Live streaming and tool calling with this model remain unverified.
