---
name: repo-image-gen
description: >-
  Generate and edit images in this repository with ComfyUI workflows and Apps
  on existing endpoints. Use for authorized Vast.ai image-generation rentals,
  profile installation, prompt and reference inputs, pose guidance, output
  retrieval and finite experiments.
---

# Generate images with ComfyUI

## Render on an existing endpoint

Choose the installed model profile and a workflow for the requested result.
In the ComfyUI workflow library, open the matching App, fill in its prompt and
reference inputs, run it and inspect the saved image. Use the editable graph
when you need node controls or CLI slot addresses. The catalog describes which
models, inputs and controls each workflow supports.
[Workflow and App catalog](../../README.md#workflows)

For the managed rental, the authenticated Bazel target obtains the HTTPS URL
from Terraform and the web login from Vault. If supplying the endpoint with
`COMFY_HTTPS_URL`, use the root URL. The client verifies the TLS certificate
and hostname. Check the connection with
`bazel run //infra/image_gen:comfy -- --json system-stats`.
[CLI access and troubleshooting](../../../../infra/image_gen/README.md#command-line-access)

For example, on a rental with the `noobai` profile, run this from the
repository root. Choose a task-owned output directory.

```sh
output="$PWD/out/image-gen"
mkdir -p "$output"
bazel run //infra/image_gen:comfy -- render \
  --workflow noobai/noobai-text-to-image \
  --slot '2.text=A watercolor of a red fox asleep on a mossy log' \
  --output-dir "$output" > "$output/render.json"
```

`render` submits, waits and downloads the original files. Read the prompt ID
and file paths from the receipt, inspect the image against the request, and
hand off the requested file or gallery. For a job that should outlive the
client, submit the prepared workflow with `--json run --workflow`, keep the
native prompt ID, then use `jobs status PROMPT_ID` and
`download PROMPT_ID -o /absolute/output/directory`. The receipt's local files
remain usable after the authenticated bridge exits.

Use `workflow slots /absolute/path/workflow.json` on the selected graph to
find its input addresses. Pass `--slot 'NODE_ID.input=value'` for a prompt,
setting or already installed image filename. Pass
`--image 'NODE_ID.image=/absolute/path.png'` to upload a local reference.
Each workflow has its own node IDs. For local ComfyUI or the repository's
CPU workflows, see the [local commands](../../../../tools/comfyui/README.md#commands).

## Choose pose inputs for Anima and MOSS-Image

On the `anima` or `moss-image` profile, use its `pose-guided.app` for a
skeleton and a scene prompt. Select a bundled PNG such as
`openposes_dance_01.png`. To change the joints, use `repo-openpose` to edit
the paired JSON and render a new PNG. Put the PNG in the skeleton input.
[Pose workflows](../../README.md#pose-references) ·
[OpenPose renderer](../../../../tools/openpose/README.md)

To keep a referenced character, choose the same profile's
`pose-and-reference.app`. Give the skeleton and the character image their
own inputs. In Anima, pose strength controls skeleton guidance. Lower denoise
preserves more of the character image, while higher denoise allows a larger
pose change. In MOSS-Image SFT, describe the posed scene in the first prompt
and specify which appearance details to transfer from the character image in
the edit instruction.

For a bundled skeleton and local character reference, set the skeleton
filename with `--slot` and upload the character with `--image`. A local
skeleton takes its own `--image` argument. Inspect the final image for limb
placement, facing and crop, then compare the face, clothing and other requested
traits with the character reference.

## Rent and install a model profile

For an authorized rental, check remaining team credit and select the hardware
profile within the agreed budget. For example, with `repo-infra`, provision
the 48 GB profile from the repository root:

```sh
export TF_VAR_hardware_profile=48gb
bazel run //infra/image_gen/tf_setup:tf.plan
bazel run //infra/image_gen/tf_setup:tf.rent
```

Review the interactive rental plan before applying it. After boot, use the
same root's `tf.refresh` and `tf.output` targets to obtain the current
instance and connection endpoints. Export wanted outputs before an authorized
`tf.release` and honor requests to retain the rental.
[Rent and connect](../../../../infra/image_gen/tf_setup/README.md#rent-and-connect) ·
[Check remaining credit](../../../../infra/vastai/README.md#check-remaining-credit)

For an authorized installation, verify the rental's SSH host key and pin the
accepted key in the task's `known_hosts`. Set `IMAGEGEN_SSH_HOST`,
`IMAGEGEN_SSH_PORT` and `IMAGEGEN_KNOWN_HOSTS` as documented. For example,
install the public Anima model and its workflows on the selected hardware:

```sh
bazel run //infra/image_gen/ansible:ansible -- --extra-vars imagegen_model_profile=anima
```

Use the Vault-injected Ansible target for a gated profile. Check the
authenticated endpoint and run the matching workflow to verify the installed profile.
[Host-key verification and profile installation](../../../../infra/image_gen/ansible/README.md)

## Run comparisons and experiments

Use the authenticated CLI for individual edits and finite batches by default.
When developing directions or using the optional buffered runner, follow the
[experiment procedure](references/experiments.md) for lineage, evaluation,
refinement, forks, cancellation and ownership. The [runner guide](../../docs/experiments.md)
documents the producer contract for requested buffered runs.
