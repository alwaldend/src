---
title: Image generation
date: 2026-11-09
description: Vast.ai ComfyUI rental with Vault-managed HTTPS credentials
---

![Image-generation architecture](assets/architecture.dark.webp)

This project owns one image-generation rental in [tf_setup](tf_setup/README.md).
It uses the reusable [ComfyUI module](../../projects/tf_modules/vastai_instance_imagegen_comfyui/README.md)
in exposed mode: a single HTTPS proxy with a generated username/password login,
plus account-key SSH access managed by [infra/vastai](../vastai/tf/README.md). The GPU must have at least 32 GiB VRAM.
The [deployment configuration](deployment.json) selects the model and hardware profiles.
The Qwen bundle includes ordinary edits, crop-composited keyframes, selected-frame
GIF assembly, both chained GIF variants and the existing RIFE engine.
The NoobAI profile includes a text-to-image App and the local Danbooru Tag
Search App. The NoobAI sequence App has a six-image, two-scene default, persistent references and
one combined GIF, with optional Canny structure guidance and RIFE interpolation.
Separate reference-sequence and scene-composer Apps expose the previous-image
and independent two-pass strategies; the composer uses shared descriptions and
an optional already-installed LoRA instead of image references.
Separate [sketch-edit Apps](../../projects/comfyui_tools/README.md#noobai-sketch-guided-edits)
take a source image and an aligned desired-outline sketch, with a painted-mask
variant for restricted edits. They reuse the existing Canny weights; their GPU
edit quality remains unverified.
The [Ansible deployment](ansible/README.md) calls the reusable `comfyui_tools`
role to install all selected models, LoRAs, node packs, dependencies and native
workflows/Apps, including the pinned interpolation tool when selected.
Terraform provisions the rental and authenticated access. `workspace_directory`
in the configuration controls the shared workspace path for both stages.
MOSS-Image SFT/Base INT8, full Chroma1-HD, FLUX.2 dev 32B FP8, Juggernaut XL v9,
HiDream-I1 Full 17B, Illustrious XL v2.0-STABLE, FLUX.2 klein Base 9B FP8,
NoobAI XL 1.1 and Qwen-Image-Edit-2511 remain selectable profiles;
see [model configuration](tf_setup/README.md#download-models).
The [Qwen-Image-2.1 profile](tf_setup/README.md#qwen-image-21) provides
text-to-image, single-image and two-reference edits, and independent
prompt-sequence generation.
The [Anima Base v1 profile](tf_setup/README.md#anima-base-v1) provides
text-to-image, image-to-image and prompt-sequence generation with an App
and an editable graph for each.
The `anima` and `moss-image` profiles also install 46 selectable pose
references and a [pose-guided workflow and App](../../projects/comfyui_tools/README.md#pose-references).
The [Krea 2 Turbo profile](tf_setup/README.md#krea-2-turbo) supports text-to-image,
image-to-image and generation guided by one or two style references. Its
prompt-sequence workflows reuse the selected inputs across a series of images.
Choose `moss-image-heal` with the [Ansible model profile selector](ansible/README.md)
to install Heal, Base and SFT INT8 ConvRot checkpoints, the shared MOSS encoder
and VAE, edit and SFT pose adapters, and the 46 OpenPose guides. The
[storyboard Apps](../../projects/comfyui_tools/README.md#moss-storyboards)
default to Heal for editing and use SFT for skeleton guidance.
The [Ming-Image 0.2 Design profile](tf_setup/README.md#ming-image-02-design)
targets 48 GB hardware and includes native ComfyUI workflows and Apps for
text-to-image, reference edits, prompt and directory sequences, and layer
decomposition.
The [MiniMax H3 Video profile](tf_setup/README.md#minimax-h3-video) installs
quantized H3 weights and saved workflows for text-to-video, first/last-frame,
and reference-conditioned video generation with stereo audio.
The additional `uso` and `umo-uno` profiles provide native FLUX.1 subject/style
and multiple-identity conditioning respectively; both have prompt sequences.
Juggernaut includes the approved IP-Adapter Plus and CLIP vision weights for
several character/style references; NoobAI and Illustrious reuse that SDXL path.
NoobAI's scene sequence, Canny and interpolated GIF pipeline have completed GPU
execution; precise pose edits and exact character identity remain limited.
Illustrious has offline packaging checks only. HiDream's GIF
workflow completed the approved eval case, with poor motion/reference quality;
its other workflows remain unverified on a GPU.
Prompt Sequence uses the native multiline
editor; blank lines in line mode provide visual spacing without extra panels.

## Identity and state

The component authenticates as `src_infra_image_gen`, declared by
[Vault Terraform](../vault/tf/approle_src_infra_image_gen.tf). Its own namespace
at mount `secrets` is `alwaldend.com/vault1/approles/src_infra_image_gen`:

| Entry              | Owner                     | Purpose                                  |
| ------------------ | ------------------------- | ---------------------------------------- |
| `vastai`           | `infra/vastai/alwaldend`  | Dedicated generated team key (`api_key`) |
| `web`              | This project's `tf_setup` | Generated HTTPS username/password        |
| `tf_backend/setup` | This project's backend    | Rental Terraform state and lock          |
| `huggingface`      | Operator or external IaC  | Optional gated-model read token          |

[The existing team root](../vastai/alwaldend/README.md) creates and delivers the
key using its own issuer and Vault identity. Its delivery policy covers only
this component's `vastai` entry. The rental reads that entry through its own
AppRole; it never reads the team's operator seed or passes an API key to the
container. The operator can bootstrap the role and browse its KV entries through
existing Vault identity membership. No general infrastructure group is required.

## Deployment status

Check [remaining team credit](../vastai/README.md#check-remaining-credit) before
renting or leaving an instance running.

The NoobAI XL 1.1 rollout used the 48 GB ComfyUI rental. The instance has
been released. See the
[NoobAI deployment record](openspec/changes/archive/2026-12-23-select-noobai-48gb/design.md)
for the instance and verification results.

The previous MiniMax H3 Video rollout provisioned a 48 GB ComfyUI rental. See the
[deployment record](openspec/changes/archive/2026-12-26-add-minimax-h3-video/design.md#deployment-on-2026-11-21)
for the instance and verification results.

The latest visible-motion trial created 48 GB Qwen instance 60921795 through
Terraform and installed it through the shared Ansible role. It completed the
owned trials and was retained under the operator's instruction. Its
[deployment record](openspec/changes/archive/2026-12-26-add-parallel-evaluations/design.md#retained-visible-motion-trial-2026-11-16)
owns the dated connection and cost observations. A later Vault authentication
failure prevented a fresh provider check during PR completion; the record is
not a live status guarantee. The preceding instance 60894930 was destroyed at
the operator's request before this rental was created.

The preceding 48 GB Qwen trial completed four structural-reference still edits and
then released test instance 60886376. The hand outline guided the pose, but
contact, scene artifacts and duplicate anatomy prevented frame/GIF acceptance.
That trial's connection outputs were cleared; its
[deployment record](openspec/changes/archive/2026-12-26-add-parallel-evaluations/design.md#native-structural-reference-trial-2026-11-16)
records installation, results and teardown.

An earlier rental used NoobAI on the 96 GB RTX PRO 6000 profile,
with retention requested. The original ten workflows were uploaded. Its endpoint
is now unavailable and the provider lookup no longer returns that instance;
the two additional App variants remain packaged for import. The
[current deployment record](openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md#noobai-96-gb-sequence-demonstration)
owns its instance identity, endpoint observations, in-place installation and
sequence/GIF results. Earlier rental observations follow.

The former personal stack was destroyed on 2026-11-10. The replacement AppRole,
scoped policies, dedicated team key, generated web login and component state
remain deployed. The earlier Flux, FLUX.2 dev, NoobAI and HiDream rentals were
destroyed at the operator's request. The operator-requested deployment on
2026-11-13 created personal instance 60406482. It was subsequently destroyed at
the operator's request; its connection outputs are cleared and no rental is
managed by this root according to that record. Component credentials remain deployed.
The requested MOSS-Image deployment created instance 60541185 on the named
48 GB RTX PRO 5000 profile. All twelve examples, including six sequence variants,
are staged; single-image SFT text-to-image and
Base layout-guided generation completed. That trial left sequence and edit/control
execution unverified. See [the historical MOSS deployment record](openspec/changes/archive/2026-12-26-add-moss-image-examples/design.md)
and the [MOSS storyboard trial](openspec/changes/archive/2026-12-26-add-moss-reference-storyboards/design.md).
USO and UMO-UNO remain source-only alternatives. The
[earlier NoobAI record](openspec/changes/archive/2026-12-26-add-parallel-evaluations/design.md)
documents deployment and its verification limits; the [earlier Chroma acceptance](openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md#full-chroma-deployment-on-rtx-pro-5000)
retains its historical workflow results. The component did not reuse personal state or credentials. Historical
Vault versions can remain protected; the shared team and operator seed remain.

Deploy the component role and follow the [rental membership rollout](../vastai/approle/README.md#membership-changes)
to grant delivery access and issue the dedicated key. Then rent
through this project's `tf_setup`, then install the selected application profile through Ansible. Each live apply requires its own reviewed
interactive plan. Building and testing the source performs none of these steps.

## Privacy boundary

The configured Vast ComfyUI image runs ComfyUI on the rented host. It is not a separate hosted
inference API, and this configuration adds no prompt/image upload service or
access logging. ComfyUI can retain generated images and prompt metadata locally;
provisioning scripts and extensions can access those files and the internet.
The image is selected directly by tag in the rental Terraform. Review optional templates, scripts, models, and extensions before use.

[Vast's privacy policy](https://vast.ai/privacy) covers its account and website
processing; it does not establish a blanket no-retention or no-training promise
for this stack. [Vast's security FAQ](https://github.com/vast-ai/docs/blob/main/guides/reference/faq/security.mdx)
describes tenant isolation and recommends Secure Cloud providers for sensitive
workloads. The module requests datacenter/verified offers and checks returned
`hosting_type=1` and `verification=verified`, rejecting absent tier metadata.
This selects Vast's certified datacenter tier; it does not establish
confidentiality against the host administrator. SSH and HTTPS
protect transport, not a workload from its machine's administrator.

Gated Flux downloads require a read-only Hugging Face token. The operator or
external IaC stores it in the `huggingface` entry as field `token`; this component only reads
it. The authenticated Ansible entry point receives it through AL injection for the gated profile and supplies it to the publisher download request.
The token is visible to rental processes and the host administrator. No Vault or
Vast account key is passed to the rental.

Keep wanted images locally and export them before releasing the rental. Stopping
retains billable storage. Destruction removes the contract's local storage but
this project cannot verify physical erasure or exclude host-made copies.
Generated login credentials also remain in the Vault-backed Terraform state
and may remain in historical Vault secret/state versions. There are no public
password outputs. Destroying the rental does not revoke copies already disclosed.

## Command-line access

For agent-run acceptance tests, finish local implementation and offline checks
before renting. Keep test rentals only while provisioning, generating or
retrieving results; treat roughly three minutes without active test work as
idle. Destroy the rental through the owning Terraform workflow before coding,
review or other local work, and clear its connection outputs with refresh-only
apply. Personal rental creation and release remain manual reviewed operations.
The separate evals composition automates only its labeled evaluation rentals. An instance being used by the
operator is outside this disposable-test rule.

Use the authenticated target for manual work on an existing rental. By
default it reads the HTTPS URL from the owning Terraform output target and
retrieves the web login through the component Vault AppRole.

### First NoobAI render

From the repository root, render the packaged sample by its catalog name.
If the rental URL has yet to be recorded in Terraform, set
`COMFY_HTTPS_URL` to the rental's root HTTPS URL before running `render`.

```sh
output="$PWD/out/comfyui/images"
mkdir -p "$output"
bazel run //infra/image_gen:comfy -- render \
  --workflow noobai/txt2img-noobai \
  --output-dir "$output" > "$output/text-to-image.json"
```

The render downloads the image into `$output` and records the prompt ID and
file paths in `text-to-image.json`. Native NoobAI workflows default to Euler
ancestral, CFG 5.5, and 25–30 steps. Text-to-image starts at 1024 × 1024.
Scene Composer starts at 832 × 1216. Sketch edit follows the source image
dimensions. Other model-card sizes (width × height) are 768 × 1344,
896 × 1152, 1152 × 896, 1216 × 832, and 1344 × 768. To render the
packaged text-to-image workflow in portrait, append
`--slot 4.width=832 --slot 4.height=1216` to its render command.
The default prompts use the model card's quality prefix and negative tags.
[NoobAI XL 1.1 model card](https://huggingface.co/Laxhar/noobai-XL-1.1/blob/814a274af2b8097c0828819d561ec74c7d0c6cea/README.md#recommended-settings)

### Render with a reference

Reuse the first render as a reference. Leave the default prompt in place or
change it with `--slot '2.text=YOUR PROMPT'`.

```sh
reference=$(jq -er '.files[0]' "$output/text-to-image.json") &&
  bazel run //infra/image_gen:comfy -- render \
    --workflow noobai/img2img-noobai \
    --image "8.image=$reference" \
    --output-dir "$output"
```

Catalog names may include the `.json` suffix. For an exported native workflow,
pass its absolute path to `--workflow`.
Supply repeatable `--slot 'NODE_ID.input=value'` options for
prompt or sampler inputs, or `--image 'NODE_ID.image=/absolute/path.png'` to
upload a reference and select it in the same command. For example, the
packaged `img2img-noobai` workflow uses `2.text` for its positive
prompt and `8.image` for its reference. In the packaged
`prompt-seq-noobai` workflow, `8.prompts` takes one panel per line.
Use `workflow slots /absolute/path/workflow.json` to find addresses in other
native workflows. Text-to-image and prompt-only sequences can omit
`--image`. The source workflow stays intact.

Search tags locally before composing a prompt. This command uses the pinned
Danbooru vocabulary and works independently of the rental.

```sh
bazel run //tools/comfyui:tags -- 'blue hair' --limit 10
```

### Troubleshooting

If you already have the managed rental's HTTPS URL, set `COMFY_HTTPS_URL`
in the environment for the authenticated target. Supply the root URL, such as
`https://192.0.2.10:36378`, with no credentials, path, query, or fragment.
The override skips the Terraform output lookup. The Bazel target still
initializes its Vault and Terraform backend plugins, needs the Vault web
login, and verifies TLS with the pinned Vast CA and endpoint hostname.

Run these commands with write access to the host's configured Bazel output
base. In a managed sandbox that mounts it read-only, Bazel can fail with
`Output base directory ... must be readable and writable`. Use the host
Bazel environment with approved access to that output base. See the
[al-bazel troubleshooting guidance](../../projects/al/skills/al-bazel/SKILL.md#diagnose-failures).

Use `bazel run //infra/image_gen:comfy -- --json system-stats` to check the
connection. For a job submitted separately with `run --workflow /absolute/path/workflow.json`,
use `jobs status PROMPT_ID` when you need progress and
`download PROMPT_ID -o /absolute/path/outputs` to retrieve its files. URLs in
job status point at the temporary loopback bridge and expire when that
invocation exits. Use `//tools/comfyui:cli` for upstream help or
unauthenticated local use.

### Manual galleries

Download the images into a task directory under ignored `out/`. Put
`gallery.html` in that directory and reference each downloaded image with a
path relative to the HTML file, such as `images/sample.png`. Open the gallery
as a local file. When handing off a gallery requested as a file, link its
absolute path and keep the HTML and images together. Reserve `html_render`
for in-conversation previews. The file uses downloaded images and opens
independently of the bridge or rental.

Reusable nodes and workflow files belong to
[ComfyUI tools](../../projects/comfyui_tools/README.md). For several panels, open
the selected profile's `prompt-seq-<profile>` workflow and follow its
[panel instructions](../../projects/comfyui_tools/README.md#prompt-sequences).

For scene-aware NoobAI generation, use
[`image-seq-noobai`](../../projects/comfyui_tools/README.md#noobai-image-sequence-app).
It opens as a native ComfyUI App with persistent references, previous-image edits
and explicit fresh-scene breaks. Its node is staged only with that workflow.
One combined GIF is generated for the selected sequence. Live deployment
observations belong to the maintained deployment record.

## Automated evaluations

The separate [evals composition](evals/README.md) configures parallel temporary
workloads, result collection and namespace-wide final/manual cleanup. Its code
and cases belong to ComfyUI tools. It does not use this personal rental's
Terraform state and does not rent during source validation.

## Architecture diagram

The diagram source is [docs/architecture.mmd](docs/architecture.mmd). It uses the
shared Alwaldend dark palette and typography, composed with the existing Mermaid
actor artwork for the requested browser actor. The local template derives both
from their owners. Build the WebP with
`bazel build //infra/image_gen/docs:architecture_dark_webp`. The documentation
consumes the rendered target directly; generated images are not checked in.
The diagram describes the configured
architecture, not an active rental. The simplified certificate label refers to
Vast's non-public instance trust chain; see the base module's certificate guidance.
