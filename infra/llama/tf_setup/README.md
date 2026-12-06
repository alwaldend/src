---
title: Llama.cpp rental
---

The [shared Vast.ai module](../../../projects/tf_modules/vastai_instance/README.md)
selects one verified datacenter GPU with at least 47 GiB of VRAM and 100 GB of
disk. Its default hourly ceiling is USD 1 including requested disk. The
selected Vast image starts one llama.cpp session at 131072 tokens and downloads
the selected GGUF on first boot. The model and context are selectable through
`TF_VAR_model` and `TF_VAR_context_size`.

## Credentials

After deploying the [AppRole](../approle/README.md), store a dedicated Vast.ai
team rental key under `alwaldend.com/vault1/approles/src_infra_llama/vastai`
in the `secrets` mount. Supply the value to the component's Vault command via
standard input.

```bash
(
  set +x
  unset llama_rental_key
  IFS= read -rsp 'Vast.ai rental key: ' llama_rental_key || exit 1
  printf '\n' >&2
  [ -n "$llama_rental_key" ] || exit 1
  printf '%s' "$llama_rental_key" |
    bazel run //infra/llama:vault.kv_put -- \
      alwaldend.com/vault1/approles/src_infra_llama/vastai api_key=-
)
```

The key is injected into Terraform and stays off the rental. SSH uses the
public key registered with [the Vast.ai account](../../vastai/tf/README.md).

## Rent and connect

Set `TF_VAR_image` to a pinned `vastai/llama-cpp` build tag or digest compatible
with the selected GGUF and the host driver. For Qwen4, select a build with
Qwen4 support and mmap-backed embedding loading. Keep the same input selection
for lifecycle operations.

```sh
export TF_VAR_image=vastai/llama-cpp:b13019-mix-d3b4684-cuda-12.9
bazel run //infra/llama/tf_setup:tf.plan
bazel run //infra/llama/tf_setup:tf.rent
bazel run //infra/llama/tf_setup:tf.refresh
bazel run //infra/llama/tf_setup:tf.output
```

Review each interactive plan before applying. Refresh after the instance
boots to obtain `https_url`. Verify the
[Vast instance certificate](../../../projects/tf_modules/vastai_instance/README.md#certificates)
before signing in. Retrieve the generated HTTP Basic login from Vault at
`credentials_path`. The browser UI is at `https_url`, the API is under
`/v1`, and `/health` reports readiness after model loading.

For SSH forwarding, verify the instance's host key before running
`ssh_forward_command`, then open the returned `local_url`.

Use `bazel run //infra/llama/tf_setup:tf.release` to review and release the
rental once you have saved any outputs you need. Release also deletes the
managed Vault web login.

## Offline validation

```sh
bazel test //infra/llama/tf_setup:all //infra/llama/approle:all
```
