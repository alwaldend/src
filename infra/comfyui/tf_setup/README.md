---
title: ComfyUI provisioning
description: Generate a Vault-backed login and rent one HTTPS-protected ComfyUI instance
---

[![The GPU host pulls the Bazel-built worker from Docker Hub. Terraform requests an IP certificate from Vault and delivers it over verified SSH. Traefik serves ComfyUI over HTTPS.](../docs/assets/architecture.svg)](../docs/assets/architecture.svg)

Dotted arrows show how the worker gets its credentials and model weights.

This Terraform root generates a 48-character random alphanumeric password,
stores `{username, password}` at mount `secrets`, path
`alwaldend.com/vault1/approles/src_infra_comfyui/web`, and then rents
one ComfyUI instance. A failed Vault write prevents rental creation.
After network assignment Terraform [requests an IP certificate](https.tf)
and sends it, the private key, the username and the bcrypt hash to the worker
over [verified SSH](#verify-the-rental-ssh-host-key). The worker starts
Traefik once the certificate has arrived and the required ComfyUI nodes have loaded.
The backend stores state under the component AppRole's `tf_backend/setup` namespace.
The rental credential is injected as `VAST_API_KEY`; Vault provider authentication
is injected separately through AL. No account API key is passed to the container.

## Rent and connect

The `src_infra_comfyui` AppRole, server issuance role and dedicated team
key were deployed on 2026-12-29. For a fresh deployment, apply
[Vault Terraform](../../vault/tf/README.md#vast-team-token-delivery),
then follow the [membership procedure](../../vastai/approle/README.md#membership-changes)
and [team credential setup](../../vastai/alwaldend/README.md).

The [worker release](../image/images.json) supplies the Docker Hub tag.
Verify that the [image has been published](../image/README.md#build-and-verify)
before renting. The generated registry combines that tag with
[deployment settings](../deployment.json) and the model catalog. Set
`TF_VAR_model_profile` and `TF_VAR_hardware_profile` before planning.
The defaults are NoobAI and the 48 GB GPU. Keep both selections for all
operations on the rental. Changing the image or model profile can replace
the instance. Export results before approving replacement.

Set `TF_VAR_rental_mode` to choose how Vast.ai ranks eligible offers for a new
ComfyUI rental. The [evaluation runner](../evals/README.md) uses the same variable.

- `short` (default) prioritizes the lowest download price per GB.
- `long-running` prioritizes the lowest hourly price including the requested disk.

Use `export TF_VAR_rental_mode=long-running` for a longer session and
`unset TF_VAR_rental_mode` to restore the default. Changing the mode alone
leaves an existing rental in place. Both modes keep the hardware and price limits.

Other model profiles remain available
as `chroma-hd`, `flux2-dev`, `juggernaut`, `hidream-i1-full`, `illustrious`, `flux`,
`qwen`, `noobai`, `uso` and `umo-uno`. Selecting a profile does not rent until an explicitly authorized apply.

The image contains the application and all supported workflow bundles.
It selects the requested nodes, stages workflows and downloads the weights
under the configured workspace. Account SSH registration remains with
[infra/vastai](../../vastai/tf/README.md). The deployment host needs OpenSSH, the registered account identity
and a [verified SSH host key](#verify-the-rental-ssh-host-key) for TLS delivery.

```sh
export TF_VAR_model_profile=noobai
export TF_VAR_hardware_profile=48gb
bazel run //infra/comfyui/tf_setup:tf.plan
bazel run //infra/comfyui/tf_setup:tf.rent
```

`rent` displays the interactive plan; review it before approving. The selected
`48gb` hardware profile requires RTX PRO 5000 Blackwell, at least 47 GiB reported
VRAM, 100 GB disk and a USD 1/hour ceiling. The optional `96gb` profile requests
at least 95 GiB reported VRAM, 150 GB disk and a USD 3/hour ceiling.
The optional `standard` profile requests one GPU with at least 32 GiB VRAM, 100 GB
disk and a USD 1/hour ceiling including disk. Terraform selects the first
qualifying Secure Cloud offer in the plan. Review the ID before approving
a new or replacement rental. Apply uses that ID even if the market order
changes. If the offer disappears, plan again. The ceiling limits the hourly rate only.

An existing rental keeps its contracted offer. SSH retries and certificate
renewals query the market but work even when no matching GPU is available.
The release target skips the market query entirely.

Model and hardware selections are independent. The named GPU filter applies
only to `48gb`; other profiles retain automatic GPU selection.

Terraform waits for the direct SSH and HTTPS mappings, then requests a
24-hour Vault certificate with the public IP as the SAN. If the SSH key
is unknown, delivery fails and the paid rental remains in state. Verify and
pin the host key, then review and retry `tf.rent` with the same selections.
The HTTPS output depends on successful delivery. Model downloads and node
loading can take longer. Check the outputs and authenticated service before rendering.
Use `tf.refresh` if the recorded network assignment needs an update and review
its interactive plan.

```sh
bazel run //infra/comfyui/tf_setup:tf.output
bazel run //infra/comfyui:comfy -- --json system-stats
```

The worker serves `https_url` once the required node classes have loaded.
The managed CLI trusts the [Alwaldend server intermediate](../../../data/ssl/alwaldend.com/README.md).
Configure that trust on browser clients and verify the IP certificate before
entering credentials. For a longer session, renew during the final hour
with another authorized `tf.rent` apply. Traefik reloads the delivered
certificate without restarting ComfyUI. Refresh alone cannot renew it.
The private key is sensitive and remains in Vault-backed Terraform state.
Retrieve the login through an authorized Vault client using the reference above;
do not paste it into logs or command arguments. `ssh_forward_command` provides
an alternative for account SSH keys. Export images before release:

```sh
bazel run //infra/comfyui/tf_setup:tf.release
```

Export files before approving any planned instance replacement. Destroy removes all versions of the managed web-login entry. Protected historical
Terraform state versions can still retain credentials. The root has
no automatic expiry or spend cutoff. See the [privacy boundary](../README.md#privacy-boundary).

## Verify the rental SSH host key

After authorized account SSH registration and rental creation, use the
corresponding local SSH identity. Account registration reads its public key
from Vault metadata. The private key stays with the operator.

1. Identify the rental by instance ID in the authenticated Vast.ai console.
   Use the public IP and mapped port for container port 22. Terraform outputs
   `ssh_host` and `ssh_port` provide connection coordinates only.
2. Read the Ed25519 host fingerprint printed by the worker in that instance's
   authenticated logs. Compare it with the key presented by the direct endpoint.
   For example, `ssh-keyscan -T 5 -t ed25519 -p <port> <host> | ssh-keygen -lf -`
   displays the endpoint fingerprint. Resolve a missing or mismatched
   fingerprint through a trusted channel before connecting.
3. Pin the verified key in the SSH client's known hosts file (normally
   `~/.ssh/known_hosts`) under `[public-ip]:mapped-port` for a nonstandard port.
   Both delivery paths require strict host-key checking. Investigate changed
   keys before replacing any pin.

## Offline validation

```sh
bazel test //infra/comfyui/tf_setup:all //infra/comfyui/image:worker_test
```

The backend-free tests use mocked providers and a local offer fixture.
They exercise login storage, profile selection, gated token delivery,
SSH forwarding and HTTPS mapping. The [worker checks](../image/README.md)
cover the packaged assets. GPU execution and certificate issuance require
a separately authorized rental.

## Download models

`model_profile` in deployment.json selects matching model downloads and saved workflows.
Every saved name uses `<type-and-qualifiers>-<profile>`, matching its generated JSON filename:

Juggernaut also stages `ref-multi-juggernaut` and
`prompt-seq-ref-multi-juggernaut`, with three shared character/style
references through IP-Adapter Plus. The two additional public safetensors files
add about 3.4 GB: the SDXL Plus adapter in `models/ipadapter` and its CLIP-ViT-H
encoder in `models/clip_vision`. Their publisher revisions are fixed in the [model catalog](../../../projects/comfyui_tools/workflows/models.json).

NoobAI provides `image-seq-noobai` and its first-party `image_sequence` module.
The worker stages the module, every
selected native workflow/App, approved Canny checkpoint and pinned RIFE engine.
Workflow files are part of the image.
This native ComfyUI App reuses original IP-Adapter
references across scenes, starts each scene from fresh noise and edits the preceding
image for subsequent actions. A line containing `---` starts a new scene. The
[App instructions](../../../projects/comfyui_tools/README.md#noobai-image-sequence-app)
cover uploads, change strength, continuation and one combined GIF. The
default includes three related poses in each of two scenes. GPU and reference
quality acceptance belongs to the current deployment record.
The separately named reference-sequence and scene-composer Apps compare that
carry-forward approach with independent two-pass sampling, fixed shared prompt
fields and optional installed LoRA weights. Both retain scene boundaries and
individual PNGs, and neither publishes per-scene GIFs.

| Profile           | Bundle                                                                             | Native workflows                                                                                                                               |
| ----------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `juggernaut`      | Juggernaut XL v9 all-in-one SDXL checkpoint                                        | `txt2img-juggernaut`, `img2img-juggernaut`, `prompt-seq-juggernaut`, `ref-style-juggernaut`, `prompt-seq-style-juggernaut`                     |
| `noobai`          | NoobAI XL 1.1 all-in-one SDXL checkpoint, SDXL Plus adapter and CLIP vision        | Seven purposes as Juggernaut, plus img2img prompt sequence; prefixed `noobai-`                                                                 |
| `illustrious`     | Illustrious XL v2.0-STABLE SDXL checkpoint, SDXL Plus adapter and CLIP vision      | Seven purposes as Juggernaut, prefixed `illustrious-`                                                                                          |
| `hidream-i1-full` | HiDream-I1 Full 17B FP16, four local text encoders, FLUX VAE                       | Eight purposes: txt2img, img2img, their prompt sequences, style and its sequence, and both GIF paths; prefixed `hidream-i1-full-`              |
| `chroma-hd`       | Full Chroma1-HD, FP16 T5 encoder, FLUX VAE                                         | `txt2img-chroma-hd`, `img2img-chroma-hd`, `ref-style-chroma-hd`, `prompt-seq-chroma-hd`, `prompt-seq-style-chroma-hd`, `gif-img2img-chroma-hd` |
| `flux2-dev`       | FLUX.2 dev 32B FP8, local Mistral FP8 encoder, FLUX.2 VAE                          | `txt2img-flux2-dev`, `ref-flux2-dev`, `prompt-seq-ref-flux2-dev`, `ref-multi-flux2-dev`, `prompt-seq-ref-multi-flux2-dev`                      |
| `flux`            | FLUX.2 klein Base 9B FP8, Qwen3 8B mixed FP8 encoder, Flux small-decoder VAE       | `ref-flux`, `ref-character-style-flux`, `prompt-seq-flux`                                                                                      |
| `qwen`            | Qwen-Image-Edit-2511 mixed FP8, Qwen 2.5 VL 7B FP8 encoder, Qwen VAE               | `ref-qwen`, `ref-character-style-qwen`, `prompt-seq-qwen`                                                                                      |
| `uso`             | FLUX.1 dev FP8 all-in-one checkpoint, USO LoRA/projector and SigLIP vision encoder | Subject reference, style reference and combined subject/two-style references, each with a sequence; prefixed `uso-`                            |
| `umo-uno`         | Same FLUX.1 dev FP8 checkpoint and UMO-UNO LoRA                                    | Single and three-identity references, each with a sequence; prefixed `umo-uno-`                                                                |

All files are fixed to publisher revisions in the [model catalog](../../../projects/comfyui_tools/workflows/models.json).
The full Chroma bundle totals about 28 GB. The optional 32B and HiDream
bundles each total about 55 GB of model files. Model and hardware selections
are independent: choose sufficient disk/VRAM for the bundle; `48gb` provides
100 GB disk and `96gb` provides 150 GB. No new model is deployed by these additions.
The worker downloads them directly on the rental.
The image profiles install the first-party `Prompt Sequence` from its packaged source. Full Chroma and HiDream additionally stage
the first-party chained img2img GIF node, using only ComfyUI's existing Torch,
NumPy and Pillow packages. Both first-party nodes are whitelisted for those profiles.
Chroma1-HD, HiDream and all three SDXL profiles restore
[RES4LYF](https://github.com/ClownsharkBatwing/RES4LYF/tree/6780724de0ddb98e7454d54bb80387836a911ece)
at the previously approved revision with its
[locked Python packages](../image/res4lyf/uv.lock). The image includes those wheels in an isolated import directory. The SDXL profiles additionally stage the explicitly approved
ComfyUI_IPAdapter_plus pack at revision a0f451a5113cf9becb0847b92884cb10cbdec0ef;
the worker enables only the modules listed for each selected profile.
The general SDXL Plus path uses the existing image environment and requires no
FaceID/InsightFace installation. Flux, FLUX.2 dev and Qwen retain only Prompt Sequence.
The [workflow definitions](../../../projects/comfyui_tools/README.md#workflow-source-and-generation)
are compiled from Libsonnet during the Bazel build; the rental receives native
JSON and does not require Jsonnet. The archived Chroma Flash examples remain
available separately and are not staged by the full Chroma profile.

Chroma1-HD stages the already approved RES4LYF pack and its unchanged locked
requirements alongside Prompt Sequence. Native graphs start at 40 Euler/beta
steps and CFG 3; style graphs use 40 RES 2M/beta57 steps and CFG 3 with the
Chroma model patcher. Img2img preserves some reference composition, while the
style path starts from fresh noise and guides style. Neither path guarantees
character identity. Both sequence graphs share their negative prompt across
all nonempty panel lines. This full checkpoint is distinct from the archived
Flash model; additional VRAM alone does not establish better image quality.

Flux uses a publisher-hosted model. Its checkpoint requires the user's
Hugging Face account access and a read-only model token. The operator or
external IaC supplies the
[Vault token entry](../README.md#identity-and-state). Terraform reads the token only for a
profile marked `hugging_face_auth` with downloads. The verified SSH installer
delivers the token alongside the certificate. It can persist in protected
Terraform state and a private file on the rental. Redirects receive no Authorization header.
Missing access must be resolved before creating paid capacity; Juggernaut and Qwen's public
bundles need no token. All profiles retain at least 32 GiB VRAM and Secure Cloud.

Juggernaut's all-in-one checkpoint goes in `models/checkpoints` and supplies
its own CLIP encoders and VAE. Its text-to-image and prompt-sequence graphs
start with a fresh 1024-square latent. The img2img graph resizes and center-crops
the reference to 1024 square, then samples at denoise 0.65. Raise denoise for
larger changes, or lower it to retain more reference structure. All three use
30 DPM++ 2M SDE/Karras steps and CFG 6.5 as starting settings. Describe the
wanted style in the positive prompt. Img2img also carries over composition;
these native graphs do not isolate only a reference's style or character.
For a reference image's style with a new scene, use
`ref-style-juggernaut`. It routes the VAE-encoded reference through
RES4LYF's style guide and the SDXL model patcher, starting generation from
fresh noise. Describe the scene and broad medium in the positive prompt.
The guide's `weight` controls influence; zero disables it. Start at 1 and
compare at the same seed. `prompt-seq-style-juggernaut` reuses that guide
for every nonempty prompt line. These are style-guided workflows,
not guarantees of style isolation or character preservation. Their sampler
starts at 30 RES 2M/beta57 steps, CFG 6.5 and full denoise; its controls differ
from the native KSampler graphs. All seven Juggernaut workflows completed with
neutral fixtures on the selected runtime; see the
[GPU acceptance record](../openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md#replacement-gpu-acceptance).
Execution does not guarantee reference fidelity or scene adherence. The adapter
workflows give more direct character/style conditioning; lower adapter weight
when references overpower the requested scene.

For FLUX.2 dev, use three Load Image nodes as combined character/style
references. Its native sequence uses the same three reference latents for
every prompt. Start at 1024 square, batch one, 28 Euler steps and FluxGuidance 4.
It uses BasicGuider with distilled positive guidance, so a negative prompt has
no sampling effect in this family. The matching Mistral encoder runs inside the
rental; no remote text-encoding API is configured. The official ComfyUI FP8
bundle is public and does not receive the gated Klein profile's Vault HF token.

For Flux Base and Qwen, select images in Load Image: image 1 supplies character and output aspect;
image 2, when present, supplies style. Describe the new action/scene and the
reference roles in the positive prompt. Flux uses native reference latents on
both conditioning branches, an encoded empty negative prompt, fresh Flux2 noise, 50 Euler steps and CFG 4.
Qwen retains native vision-language and reference-latent conditioning,
`index_timestep_zero`, shift 3.1, CFG normalization, 40 Euler/simple steps,
CFG 4 and denoise 1. These are reference-guided generation workflows; they do
not guarantee exact style isolation or character continuity.

## Additional model options

### Anima Base v1

Set `TF_VAR_model_profile=anima`.
The installer stages the public Anima Base v1 checkpoint, Qwen3 0.6B text
encoder and shared Qwen Image VAE. The three files total about 5.6 GB. The
pose-guided workflow adds the 75 MB Preview-2 adapter and the matching
`AnimaControlApply` node. The adapter publisher specifies noncommercial
use of the weights. See the [adapter model card](https://huggingface.co/Claquasse/Anima-Control-Pose).

Open the [Anima workflows and Apps](../../../projects/comfyui_tools/README.md#anima-base-v1)
from the ComfyUI workflow library.

### Krea 2 Turbo

Set `TF_VAR_model_profile=krea-2`.
The public bundle uses about 19.4 GB of disk for the shared Turbo INT8 ConvRot
checkpoint, Qwen3-VL 4B FP8 encoder, Qwen Image VAE and style-reference LoRA.
The existing `48gb` hardware profile is the target for this preset. Peak VRAM
and generation speed on that rental remain unmeasured.

The worker stages the saved workflows and the repository's prompt-sequence
nodes together. A sequence can start each image from noise, reuse the same
source image, or apply one or two style references to each prompt.
See the [Krea 2 workflow guide](../../../projects/comfyui_tools/README.md#krea-2-turbo)
for inputs and sampling controls.

### Qwen-Image-2.1

Set `TF_VAR_model_profile=qwen-image-2-1`
on the existing 48 GB hardware option. The managed bundle downloads about
17.3 GB of public weights, including the INT8 diffusion model, INT8 Qwen3-VL 8B
encoder and BF16 Qwen-Image-2.1 VAE.

The [workflow and App catalog](../../../projects/comfyui_tools/README.md#qwen-image-21)
lists the inputs and sampling defaults.

### Ming-Image 0.2 Design

Set `TF_VAR_model_profile=ming-image`. Use the existing `48gb` hardware
profile. This public profile needs no Hugging Face token.

The profile installs about 64 GB of model files. Generation and editing load
the BF16 Design checkpoint and INT8 Ling encoder by default, and share the BF16
RGBA VAE. The INT8 Design checkpoint is available in the editable graphs.
Layer decomposition loads its own INT8 checkpoint and encoder. The pinned
runtime already supplies the native Ming model support.

See the [workflow and App catalog](../../../projects/comfyui_tools/README.md#ming-image-02-design).
The 48 GB target is based on the selected weights and workflow defaults. Peak
VRAM and image quality still require a GPU run.

### MiniMax H3 Video

Set `TF_VAR_model_profile=minimax-h3-video`.
The `48gb` hardware profile supplies the RTX PRO 5000 Blackwell and a 100 GB disk.
The H3 bundle uses about 65 GB of disk for the pruned INT8 FL2VA and Ref2VA
denoisers, Turbo LoRA, NVFP4 text encoder, and standard video and audio VAEs.
Check free disk and system RAM for offloading when installing alongside
existing models.

Open a saved workflow from the ComfyUI workflow library. Each comes with the
installed weights selected and generates an MP4 with stereo audio.
The [workflow guide](../../../projects/comfyui_tools/README.md#minimax-h3-video)
lists the files and keyframe and reference inputs. MiniMax's official 2K regeneration stage
is available through its [hosted API](https://www.minimax.io/news/minimax-h3-open-source).

### MOSS-Image examples

The `moss-image` profile downloads about 21.4 GB from
[Comfy-Org/MOSS-Image](https://huggingface.co/Comfy-Org/MOSS-Image/tree/2929efe3cdd506c0a430bcfca70a9a8d805cc095):
SFT and Base INT8 denoisers, Qwen3.5 9B INT8, the small FLUX.2 VAE, and the
edit and color/depth LoRAs. Files use immutable publisher URLs in the model catalog. All downloads are
public. The pose-guided workflow adds the 290 MB
[SFT pose LoRA](https://huggingface.co/thedeoxen/MOSS-Image-pose-control-lora)
and uses the native MOSS edit encoders.

The six single-image examples cover SFT/Base text-to-image, SFT/Base layout guidance,
image editing and prepared color/depth maps. The six original
examples have prompt-sequence counterparts with shared negative text, progress
and grouped ordered filenames. The worker stages those workflows and the
50-step Euler Base and two-reference image-edit variants. The
[storyboard Apps](../../../projects/comfyui_tools/README.md#moss-storyboards)
allow changing the edit checkpoint. The `moss-image-heal` installation
includes all three denoisers, the shared encoder and VAE, and the edit and pose adapters.
See
[workflow instructions](../../../projects/comfyui_tools/README.md#moss-image-examples)
for inputs and sampling defaults. The existing ComfyUI v0.44.0 runtime provides
their native nodes. The examples omit optional prompt enhancement and automatic
MoGe depth estimation. GPU acceptance is recorded separately in the
[MOSS deployment record](../openspec/changes/archive/2026-12-26-add-moss-image-examples/design.md).

### Other profiles

[USO](https://docs.comfy.org/tutorials/flux/flux-1-uso) and
[UMO-UNO](https://github.com/bytedance/UMO) are optional
native ComfyUI profiles. USO downloads about 18.6 GB, including its FLUX.1 dev
FP8 checkpoint with local text encoders and VAE, a LoRA, a style projector and
SigLIP vision weights. UMO-UNO downloads about 19.2 GB, sharing that checkpoint
and adding its own LoRA. All five registry files are fixed to publisher
revisions. Both use the existing runtime image and Prompt Sequence node;
neither installs another custom-node pack or Python requirement. These model
options have only offline packaging/graph validation, without GPU or
reference-quality acceptance.

For USO, `ref-uso` uses one subject; `ref-style-uso` uses
one style image; `ref-character-style-uso` uses one subject and two style images.
Use the same image in both style inputs when only one style reference is
needed. Each has a sequence counterpart. Subject references are resized with
aspect preserved, starting at a 1024-pixel longest side. Style images use the
native SigLIP crop control. UMO-UNO offers a single-reference or ordered
three-reference path; its publisher's starting reference size is 512 pixels
on the longest side. Repeating one subject in multiple inputs is not a
substitute for separate identities. It has no USO style-projector branch.
Describe reference roles and the wanted scene in natural language.

Both families start from fresh noise, with editable 1024-square output size,
Euler/simple sampling and CFG 1. USO starts at 20 steps and FluxGuidance 3.5;
UMO starts at 25 steps and FluxGuidance 4. The zeroed negative branch has no
effect at CFG 1, including the sequence node's negative output. Sequences reuse
the same original reference inputs per panel, showing progress and unique
grouped filenames. These are independent reference-conditioned panels, not
joint attention across the sequence. No reference workflow guarantees exact
style isolation or identity continuity.

The profiles below remain selectable; later rental and acceptance observations
belong to the linked deployment record. Model size alone does not predict
comic quality or reference adherence.

- [NoobAI XL 1.1](https://huggingface.co/Laxhar/noobai-XL-1.1) is an SDXL
  illustration fine-tune. Its publisher recommends Euler ancestral, 25–30
  steps and CFG 5–6. The starting preset uses 30 steps and CFG 5.5.
- [Illustrious XL v2.0-STABLE](https://huggingface.co/OnomaAIResearch/Illustrious-XL-v2.0)
  is another SDXL illustration model. Its matching starting preset is
  provisional, not a measured quality recommendation.
- [HiDream-I1 Full](https://huggingface.co/HiDream-ai/HiDream-I1-Full) is a 17B
  alternative. The denoiser is FP16; its published Llama 3.1 8B encoder is FP8.
  The bundle also reuses the existing FP16 T5 and FLUX VAE, plus model-specific
  CLIP-L/G. Native sampling follows the
  [official workflow](https://github.com/Comfy-Org/workflow_templates/blob/a8bc07a76478dfada740fa8fa49ac87be1bff519/templates/hidream_i1_full.json):
  50 UniPC/simple steps, CFG 5, shift 3.

The 48 GB option can rely on ComfyUI's model offloading for the larger bundle;
peak VRAM, speed and style-patcher compatibility remain unmeasured. Several
models can be stored on disk and loaded as needed. Two 9B FP16 denoisers alone
need about 36 GB before encoders, activations and runtime overhead; three need
about 54 GB and cannot all remain resident on 48 GB. Quantization changes that
calculation, and ComfyUI may unload models between jobs.

The `downloads` registry owns each immutable publisher URL and destination kind.
Each model profile's `components` map assigns a registry filename to each
workflow role. To install other registered files alongside them, list those
filenames in `extra_downloads`. Set `download_models` to `false` on a profile
to skip all its model downloads and use files already installed under the
component filenames. The [worker archives](../image/README.md#contents-and-startup)
supply the revisions checked when reusing rentals. The `custom_nodes`
registry lists the required ComfyUI classes.
URLs must contain no credentials. Source and acceptance assets remain
neutral; private prompts, uploads and generated images do not belong in Git.

Rebuild and publish a new image revision after changing the catalog,
workspace or application assets. Review any rental replacement before applying.
The `qwen-image-2-1-omni` profile uses PyTorch cross-attention on Blackwell.

The retired personal rental was destroyed. The new component credentials and
Qwen rental were subsequently deployed under separate user authorizations.
The Base replacement was created and then destroyed at the operator's request, retaining component credentials. Base GPU workflow acceptance was superseded by that release. Connection coordinates
come from the owning Terraform outputs. Implementation,
teardown and acceptance evidence is recorded in the
[owning change](../openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md).
