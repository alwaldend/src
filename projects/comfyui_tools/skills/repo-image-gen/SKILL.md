---
name: repo-image-gen
description: >-
  Generate and edit images in this repository with ComfyUI workflows and Apps
  on existing endpoints. Use for authorized Vast.ai image-generation rentals,
  worker profile selection, prompt and reference inputs, pose guidance, output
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
`COMFY_HTTPS_URL`, use the root URL. The client verifies the rental IP certificate against
the Alwaldend server intermediate. Check the connection with
`bazel run //infra/comfyui:comfy -- --json system-stats`.
[CLI access and troubleshooting](../../../../infra/comfyui/README.md#command-line-access)

For example, on a rental with the `noobai` profile, run this from the
repository root. Choose a task-owned output directory.

```sh
output="$PWD/out/image-gen"
mkdir -p "$output"
bazel run //infra/comfyui:comfy -- render \
  --workflow noobai/txt2img-noobai \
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

On the `anima` or `moss-image` profile, use its `pose-<profile>.app` for a
skeleton and a scene prompt. Select a bundled PNG such as
`openposes_dance_01.png`. To change the joints, use `repo-openpose` to edit
the paired JSON and render a new PNG. Put the PNG in the skeleton input.
[Pose workflows](../../README.md#pose-references) ·
[OpenPose renderer](../../../../tools/openpose/README.md)

To keep a referenced character, choose the same profile's
`pose-ref-<profile>.app`. Give the skeleton and the character image their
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

## Rent a worker with a model profile

For an authorized rental, check [remaining team credit](../../../../infra/vastai/README.md#check-remaining-credit)
and the agreed hardware and price limits. Confirm that the
[worker release](../../../../infra/comfyui/image/README.md) is published.
Confirm that the image-generation AppRole can issue Alwaldend server
certificates and that the registered SSH identity is available. Choose
the model and hardware together before reviewing the rental plan.
For gated profiles, confirm publisher access and the existing component Vault
token before renting. Public profiles need no model credential.

For example, to rent the 48 GB GPU with Anima, run from the repository root.

```sh
export TF_VAR_hardware_profile=48gb
export TF_VAR_model_profile=anima
bazel run //infra/comfyui/tf_setup:tf.plan
bazel run //infra/comfyui/tf_setup:tf.rent
```

Review the interactive plan before applying. Keep both selections for
subsequent operations. Image or profile changes can replace a paid rental
and discard its disk. Export wanted files first and confirm replacement is
in scope. Use the same root's `tf.output` and, when authorized and needed,
`tf.refresh` to obtain the current endpoints.

The Ubuntu worker starts its own OpenSSH server in Vast entrypoint mode.
Compare the direct endpoint's Ed25519 fingerprint with the worker's
fingerprint in the authenticated instance logs. Terraform sends the
24-hour Vault IP certificate, hashed login and any gated model token
over verified SSH. If delivery fails, the paid rental may
still be running. [Verify and pin the direct SSH host key](../../../../infra/comfyui/tf_setup/README.md#verify-the-rental-ssh-host-key)
and retry the authorized apply with the same selections. Keep strict host-key
checking enabled. A longer rental needs an authorized renewal apply in the
final hour of validity.

The image includes the application, nodes and workflows. It downloads the
selected weights at startup. Traefik opens HTTPS after certificate delivery
and node loading. Check the authenticated endpoint with
`bazel run //infra/comfyui:comfy -- --json system-stats`, then render and
inspect a matching workflow. Honor retention requests. Export results before
an authorized `tf.release`. See [rent and connect](../../../../infra/comfyui/tf_setup/README.md#rent-and-connect).

## Run comparisons and experiments

Use the authenticated CLI for individual edits and finite batches by default.
When developing directions or using the optional buffered runner, follow the
[experiment procedure](references/experiments.md) for lineage, evaluation,
refinement, forks, cancellation and ownership. The [runner guide](../../docs/experiments.md)
documents the producer contract for requested buffered runs.
