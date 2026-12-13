---
title: Image-generation application installation
---

The playbook loads the profile registry and runtime declaration, translates them
into ordinary role variables, then calls the shared
[comfyui_tools role](../../../projects/ansible_collection/roles/comfyui_tools/README.md).
It installs every selected workflow/App, model file (including LoRAs and
ControlNet), approved Git node pack, first-party node, hash-locked Python
requirement and optional pinned Video2X/RIFE engine. The existing image supplies
ComfyUI and its Python environment. Both fresh installation and updates use
this same role. Terraform provisions the rental and secured access. The ComfyUI
role delegates model file installation to the shared
[Vast.ai model files role](../../../projects/ansible_collection/roles/vastai_model_files/README.md).

The [model catalog](../../../projects/comfyui_tools/workflows/models.json) defines the profiles.
[Deployment settings](../deployment.json) select the default profile and `workspace_directory`.
The playbook combines that directory with the application name from the
shared runtime declaration. The same workspace setting is passed to Terraform's
native bootstrap. Changing it is not an in-place migration of existing data.

The Anima, MOSS-Image and MOSS-Image-heal profiles install 46 pairs of OpenPoses references with
their workflows. Select a skeleton such as `openposes_dance_01.png` in the
Load Image node. Its editable reference is `ComfyUI/input/openposes/dance_01.json`. The
[OpenPose renderer](../../../tools/openpose/README.md) can render edited JSON.

The role preserves other inputs, outputs and unselected files. It waits for aggregate
idle counts before installation, loaded-code changes and restart; it never
reads job prompts, history or queue entries. Changed application inputs notify
one restart. Coordinate an idle maintenance window because another client can
still submit work during installation. Workflows can be copied without restart.

## Verify the rental SSH host key

After authorized account SSH registration and rental creation, use the
corresponding local SSH identity. Account registration reads its public key
from Vault metadata. The private key stays with the operator.

1. Identify the exact rental by instance ID in the authenticated Vast.ai
   instance record. Use its reported direct SSH host and port and its reported
   SSH proxy host and port. The image-generation Terraform outputs
   `ssh_host` and `ssh_port` provide connection coordinates only.
2. Prefer an independently trusted fingerprint for that instance. For
   example, if an independently authenticated provider console is available
   for the same instance, read its Ed25519 fingerprint with
   `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`. Compare it with
   the fingerprint of the key presented by the endpoint you will use.
   Resolve any mismatch through the trusted channel before connecting.
3. If no independent fingerprint is available and the applicable trust policy
   permits trust on first use, query the direct and proxy endpoints separately
   with `ssh-keyscan -T 5 -t ed25519 -p <port> <host>`. Compare the Ed25519
   public keys or their SHA-256 fingerprints, ignoring each scan's endpoint
   label. Earlier rentals used matching results as a first-use cross-check.
   The match confirms that both paths presented the same key. Both paths
   depend on the provider, so their agreement gives no independent attestation
   of the key. If a scan is missing, ambiguous, or disagrees, resolve the
   discrepancy through a trusted channel before connecting.
4. Pin the accepted key under the exact endpoint used by the SSH consumer in
   a task-owned `known_hosts` file. OpenSSH uses `[host]:port` for non-default
   ports. Keep strict host-key checking enabled. Investigate changed keys
   before replacing any pin. Pass the file with `IMAGEGEN_KNOWN_HOSTS`.

## Run the playbook

```sh
export IMAGEGEN_SSH_HOST=PROVIDER_REPORTED_HOST
export IMAGEGEN_SSH_PORT=PROVIDER_REPORTED_PORT
export IMAGEGEN_KNOWN_HOSTS="$PWD/out/TASK/known_hosts"
bazel test //infra/image_gen/ansible:ansible.syntax
bazel run //infra/image_gen/ansible:ansible
```

Pass `-- --extra-vars imagegen_model_profile=anima` to select a
registered model for one installation. Without this argument the playbook uses
the model selection in `deployment.json`.

The `qwen-image-2-1-omni` profile selects PyTorch cross-attention for masked
attention on the RTX PRO 5000 Blackwell.

Pass `-- --skip-tags workflows` to preserve later App/workflow edits. The syntax
entry point does not authenticate or connect to hosts. Public profiles need no Vault model-token entry. For a gated profile, use
`bazel run //infra/image_gen/ansible:ansible.huggingface`: the existing AL injector
reads the optional model token through the component identity and exports only
`COMFYUI_HUGGING_FACE_TOKEN` to Ansible. The role requires it when the selected
profile declares `hugging_face_auth` and has model downloads. Workflow-only runs
need no token. No Vault or Vast API credential is exported to Ansible or installed
on the rental.

The local role acceptance fixture verifies installation and update safety
without a rental. No deployment is implied by source validation. Changing a
retained instance's Terraform startup can replace it; use this Ansible target
for application updates instead.
