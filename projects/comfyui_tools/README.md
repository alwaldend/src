---
statuses:
  - maintenance
title: ComfyUI tools
description: Reusable ComfyUI custom nodes and image-generation workflows
---

This project owns reusable ComfyUI nodes, workflows and evaluation tooling. Each node has its
own directory under nodes/, with its implementation, test and
README. Workflow definitions are grouped by model under workflows/. Their [model catalog](workflows/models.json) defines model profiles and download metadata shared with deployment. Evaluation code and reusable cases live here; run configuration and deployment,
model downloads, credentials and rental state belong to
[image-generation infrastructure](../../infra/image_gen/README.md). The
[repository CLI and local launchers](../../tools/comfyui/README.md) remain in
`tools/comfyui`.

## Workflows

The workflow files, including the [Flux panel sequence](workflows/flux/prompt-seq-flux.json), contain single-reference, character/style and
prompt-sequence graphs for FLUX.2 klein Base and Qwen-Image-Edit, plus
Juggernaut XL v9, NoobAI XL 1.1, Illustrious XL v2.0-STABLE, HiDream-I1 Full,
full Chroma, MOSS-Image and archived Chroma Flash examples. All files use `<type-and-qualifiers>-<profile>.json`; the saved
workflow name uses that same basename. Load a matching JSON in ComfyUI or pass it to the
authenticated infrastructure CLI. Each graph requires its matching models and
nodes; the rental's [model profile](../../infra/image_gen/tf_setup/README.md#download-models)
selects which files to install. Keeping a workflow here does not install its
dependencies or establish runtime acceptance.

The [Juggernaut txt2img](workflows/juggernaut/txt2img-juggernaut.json),
[img2img](workflows/juggernaut/img2img-juggernaut.json) and
[prompt sequence](workflows/juggernaut/prompt-seq-juggernaut.json) use
the native SDXL checkpoint loader with the encoder and VAE bundled in the
checkpoint. Start with 1024-square output, 30 DPM++ 2M SDE/Karras steps and CFG
6.5. Img2img starts at denoise 0.65 and preserves some reference composition;
it does not extract only its style. Use [style reference](workflows/juggernaut/ref-style-juggernaut.json) for
a new scene guided by a reference image, or
[style prompt sequence](workflows/juggernaut/prompt-seq-style-juggernaut.json)
for several panels sharing that style. Both use the previously approved
RES4LYF pack, its SDXL patcher and a VAE-encoded style guide while sampling
from fresh noise. The guide's weight starts at 1; zero disables it for a
fixed-seed comparison. Describe the broad medium and new scene in the prompt.
These graphs start at 30 RES 2M/beta57 steps and CFG 6.5. They guide style;
they do not guarantee exact style isolation or character preservation.
Offline graph checks do not establish GPU execution or style quality.

For several references that contain both characters and style, use
`ref-multi-juggernaut`, or `prompt-seq-ref-multi-juggernaut`
for a sequence. Select three reference files; reuse a file if you have fewer.
Each reference is resized and center-cropped to 512 square, then all three feed
the approved SDXL Plus IP-Adapter with concatenated reference embeddings. The
standard SDXL sampler starts from fresh noise. The adapter's `weight` starts at
0.8; raise it for more reference influence or lower it for more prompt freedom.
For more scene adherence, try weight 0.5 and `end_at` 0.8; this retained the
neutral references' geometric style while adding the requested reading scene
in the live comparison. Keep `linear` for general subject/style conditioning. Describe the wanted scene,
characters and medium in text as well. These workflows guide appearance and style;
they do not guarantee exact identities or isolate every character in a crowded
reference. The sequence uses the same references for each panel.

The adapter uses the approved
[ComfyUI_IPAdapter_plus revision](https://github.com/cubiq/ComfyUI_IPAdapter_plus/tree/a0f451a5113cf9becb0847b92884cb10cbdec0ef)
and publisher-pinned SDXL Plus and CLIP-ViT-H weights. Upstream is in
maintenance-only mode; future runtime upgrades need compatibility validation.
The older RES4LYF style graphs retain the upstream `float64` style-patcher
default to avoid mixing float32 reference features with its float64 SDXL branch.

`noobai` and `illustrious` provide the same seven SDXL workflow purposes
as Juggernaut. NoobAI also provides
`prompt-seq-img2img-noobai`: enter one prompt per nonempty line in
Prompt Sequence; every image starts from the same original reference. It exports
a preview and ZIP with the individual PNGs. Adjust output dimensions in
ImageScale and denoise in KSampler
(default 0.65). They reuse the shared SDXL builder, style patcher and approved
IP-Adapter/CLIP vision weights. Native graphs start at 30 Euler ancestral/normal
steps and CFG 5.5; NoobAI uses neutral tag-style starting prompts. These are
starting presets, with no new GPU acceptance or reference-quality claim.

`hidream-i1-full` provides text-to-image, img2img, style-reference, all three panel
sequences and ordinary/masked chained img2img GIFs. The img2img sequence reuses
the same original reference for each prompt, with editable output dimensions
and denoise. Native graphs use 50 UniPC/simple steps,
CFG 5 and shift 3, following the official full-model example. They load four
local text encoders: CLIP-L, CLIP-G, T5 and Llama 3.1 8B. Style graphs reuse
RES4LYF with its dedicated HiDream patcher and style sampler. This is style
guidance; it is not a trained character-reference adapter. Its GIF workflow
completed the approved plush case on a verified datacenter CMP 170HX 40 GiB
on 2026-11-11. The output drifts in appearance and does not establish convincing
petting motion. Other HiDream workflows still have offline packaging checks
only; their GPU execution and output quality remain unverified.

`uso` provides native subject-only, style-only and combined subject/two-style
reference workflows, each with a prompt-sequence variant. `umo-uno` provides
single and three-identity reference workflows and their sequences, without
USO's style-projector branch. They share the native FLUX.1 graph builder,
load matching model adapters and preserve the publisher's reference positioning.
All sequences reuse the same original reference inputs per prompt and keep
progress plus uniquely grouped filenames. Both families expose output size
and native sampling controls. At CFG 1 their sequence negative output is
unused. See the [model options](../../infra/image_gen/tf_setup/README.md#additional-model-options)
for workflow names, reference roles and starting settings. Source and offline
packaging are available; GPU compatibility and reference quality are untested.

All seven Juggernaut workflows completed on the replacement rental on
2026-11-10, producing 13 neutral 1024-square images at 30 steps. Both style paths
completed without the reported dtype error. This establishes execution for the
selected runtime; reference fidelity and scene adherence still depend on inputs
and guidance settings. The original WCT paths produced softer images in this
check than the adapter path. Deployment evidence belongs to the
[owning infrastructure record](../../infra/image_gen/openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md#replacement-gpu-acceptance).

For FLUX.2 dev 32B, use `txt2img-flux2-dev` without a reference,
`ref-flux2-dev` with one image, or `ref-multi-flux2-dev`
with three images. Both reference paths have a matching `prompt-seq`
variant. Reference images supply character and style through native VAE latents. Start at
1024 square, 28 Euler steps and FluxGuidance 4. This model uses distilled
positive guidance and has no negative branch; the sequence node's negative
output is unconnected in this family. Its Mistral text encoder runs locally.

The `chroma-hd` profile provides text-to-image, image-to-image,
style-reference, prompt-sequence and style-prompt-sequence workflows with the
full Chroma1-HD checkpoint, FP16 T5 and original VAE, plus a chained img2img GIF
workflow with one prompt per frame. Native sampling starts at
40 Euler/beta steps and CFG 3; style sampling uses the already approved
RES4LYF Chroma patcher and 40 RES 2M/beta57 steps with CFG 3. Its style guide
starts at weight 0.5 and ends at step 15, which preserved more detail than
weight 1 through all steps in the controlled neutral comparison. The two sequences
use the existing multiline node and shared negative prompt. Img2img preserves
composition; the style path guides style from fresh noise and does not promise
character identity. The archived `*-chroma` workflows retain their Flash
defaults as archived examples.

The [full Chroma GPU acceptance](../../infra/image_gen/openspec/changes/archive/2026-12-26-add-imagegen-rental/design.md#full-chroma-deployment-on-rtx-pro-5000)
verifies execution and ordered outputs, with significant visual limits: img2img
can preserve the source too strongly, the style guide can blur detail, and comic
wording can elicit extra panels and lettering. Start with native text-to-image;
reference and sequence paths require prompt/strength tuning for useful results.

## Text-to-image Apps

Build the workflow catalog with `bazel build //projects/comfyui_tools/workflows:catalog`.
Under `bazel-bin/projects/comfyui_tools/workflows/catalog/`, open the model directory
and import its `txt2img-*.app.json` file into ComfyUI. The catalog includes
Apps for Juggernaut XL, NoobAI XL, Illustrious XL, HiDream-I1 Full, Chroma HD,
Chroma Flash, FLUX.2 dev, Anima Base v1, and MOSS-Image SFT, Base and Heal.

Enter a prompt, adjust the canvas size and sampling controls, and run the App
to see saved images. Models that use negative conditioning expose a negative
prompt. The FLUX.2 dev App uses distilled guidance and expects dimensions in
multiples of 16. Install the matching model files before running the App.

## Danbooru tag search

Use the standalone [Danbooru Tag Search App](nodes/danbooru_tag_search/README.md)
to look up prompt tags. The optional installation bundle includes the search
node and the repository-pinned vocabulary.

## Pose references

The [OpenPoses Collection](../../third_party/com_civitai_chrgriffin_openposes/README.md)
provides 46 skeleton PNGs and matching editable COCO-18 body keypoints.
With the `anima` or `moss-image` profile installed, open
`pose-anima.app` or `pose-moss-image.app` in the workflow
library. Choose a PNG from the image picker (start with
`openposes_dance_01.png`), describe the character and scene, and run the App.
Both workflows scale the pose to about one megapixel while preserving its
aspect ratio and use that size for generation.

To change the joints, edit a copy of the corresponding
`ComfyUI/input/openposes/<stem>.json`, render it with the
[OpenPose CLI](../../tools/openpose/README.md), and upload the resulting PNG.
The installed collection supplies body joints only. The editable graphs use
the [Anima Preview-2 pose adapter](https://huggingface.co/Claquasse/Anima-Control-Pose)
and the [MOSS-Image-SFT pose adapter](https://huggingface.co/thedeoxen/MOSS-Image-pose-control-lora),
respectively. Both start at strength 1. The MOSS workflow uses SFT.

To supply a character image as well, choose the App for the installed profile.
Select the skeleton for the pose, upload the character reference in the second
image picker, and describe the desired scene.

- `pose-ref-anima.app` scales and center-crops the character image
  to the skeleton canvas and uses it as the starting image. Denoise starts at
  0.65. Lower it to retain more of the source image, or raise it if the
  original pose persists. Pose strength controls the skeleton separately.
- `pose-ref-moss-image.app` generates a posed subject, then uses
  that render as Image 1 and the character reference as Image 2 in a second
  sampling pass. Use the edit instruction to specify which features to take
  from Image 2, such as the hair, face or outfit.

## Anima Base v1

Open the `.app.json` file for the App view or the matching `.json` file to
edit the graph. Text-to-image starts at 1024 × 1024 with 30 Euler steps, the simple
scheduler and CFG 4. Anima accepts illustration descriptions, tags or both.
[Anima model card](https://huggingface.co/circlestone-labs/Anima/blob/6e0b2da2112573380abfb6a1435a60a994b254f2/README.md) <!-- trufflehog:ignore Public Hugging Face model-card revision. -->

- `txt2img-anima` generates a new image from a prompt and negative prompt.
- `img2img-anima` takes a source image and a prompt describing the
  desired result. The graph resizes and center-crops the source to the chosen
  dimensions. Denoise starts at 0.65.
- `prompt-seq-anima` starts from noise and takes one prompt per nonempty
  line with optional shared context.
- `prompt-seq-ref-multi-anima` starts each panel from the same blend
  of two uploaded reference images. Its App exposes the blend and denoise controls.

See the [Anima profile](../../infra/image_gen/tf_setup/README.md#anima-base-v1)
for managed installation.

## Krea 2 Turbo

The `krea-2` profile installs an editable graph and a matching ComfyUI App
for each workflow below. Open `<type-and-qualifiers>-krea-2.json` in Graph Mode or
`<type-and-qualifiers>-krea-2.app.json` in App Mode.

| Purpose                                         | Input and behavior                                                                                                                     |
| ----------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `txt2img`                                       | Generate a new image from a prompt.                                                                                                    |
| `img2img`                                       | Resize and center-crop a source image, then vary it according to the prompt. Lower denoise preserves more of the source.               |
| `ref-style`, `ref-style-dual`                   | Generate a new scene from noise, using one or two uploaded images to guide its style.                                                  |
| `prompt-seq`                                    | Generate independent panels from noise, one per prompt.                                                                                |
| `prompt-seq-img2img`                            | Start each panel from the same uploaded image.                                                                                         |
| `prompt-seq-ref-multi`                          | Start each panel from a blend of two uploaded images. Adjust the blend and denoise to control how much of each source carries through. |
| `prompt-seq-img2img-chained`                    | Start the first panel from noise and each subsequent panel from the preceding result.                                                  |
| `prompt-seq-style`, `prompt-seq-ref-style-dual` | Start each panel from noise and reuse the same one or two style references throughout.                                                 |

The default canvas is 1024 × 1024. For landscape or portrait, 1536 × 1024
and 1024 × 1536 are practical starting sizes. The [official Turbo inference
guide](https://github.com/krea-ai/krea-2#turbo-oss_turbo) gives a 1K–2K
range and uses 2048 × 2048 in its example. Choose multiples of 16.
Sampling uses the Turbo INT8 ConvRot
checkpoint with eight Euler steps, the simple scheduler and CFG 1, matching
the [official ComfyUI Turbo INT8 workflow](https://github.com/Comfy-Org/workflow_templates/blob/main/templates/image_krea2_turbo_t2i_int8.json).
Krea’s CLI uses CFG 0 to disable guidance. ComfyUI’s KSampler uses CFG 1
for the same positive-only prediction.
Style workflows apply the Krea 2 style-reference LoRA. For sequences, enter
one prompt per nonempty line and put details that apply to every panel in
the shared context. See [prompt sequences](#prompt-sequences) for output
files and the [rental profile](../../infra/image_gen/tf_setup/README.md#krea-2-turbo)
for installation.

## MOSS-Image examples

The `moss-image` family supplies native examples and prompt-sequence variants, adapted from the
[official templates](https://github.com/Comfy-Org/workflow_templates/tree/36ecd0663961c5e1e83f7c0ea521658b33b36bbc/templates)
as compact native graphs without the optional LLM prompt enhancer. Their model
files come from the infrastructure profile; generation uses local Qwen3.5 text
encoding and the small FLUX.2 VAE.

- `txt2img-moss-image` and `txt2img-base-moss-image` use SFT and Base,
  respectively, with 1024-square output, 25 ER-SDE/simple steps, CFG 2.5 and
  layer-22 skip guidance through the first half of sampling.
- `txt2img-base-euler-50-moss-image` uses the Base checkpoint with
  50 Euler/simple steps and CFG 3.
- `layout-moss-image` and `layout-base-moss-image` add an editable
  native bounding-box canvas. Edit the box description and overall caption;
  canvas size drives the prompt coordinates and output latent dimensions.
- `edit-moss-image` requires `reference.png` selected in Load Image. Edit
  its instruction; the example uses the SFT edit LoRA, `Moss-Image-Edit` reference
  conditioning on both branches, 30 Euler/normal steps and CFG 4. The reference
  is scaled to about one megapixel and determines the output dimensions.
- `edit-ref-dual-moss-image` takes Image 1 as the base and Image 2
  as the donor. Select both files and identify the replacement in the prompt.
  The base image determines the output dimensions.
- `control-color-depth-moss-image` requires prepared `color-map.png` and
  `depth-map.png` selected in their Load Image nodes. Start with both maps at
  1024 square. Region colors are identifiers; depth is white near the viewer.
  Disconnect an optional map input to use only the other map. Change the latent
  dimensions when using another size. The example uses the control LoRA,
  layer-24 skip guidance, shift 5, temporal score rescaling, 25 ER-SDE/simple
  steps, CFG 3 and control ending at 60% of sampling. It does not estimate depth.

The sequence variants use the existing multiline Prompt Sequence node:

- `prompt-seq-moss-image` and `prompt-seq-base-moss-image`
- `prompt-seq-layout-moss-image` and `prompt-seq-layout-base-moss-image`
- `prompt-seq-edit-moss-image`
- `prompt-seq-color-depth-moss-image`

Enter one panel prompt per nonempty line, shared context and shared negative
text in Prompt Sequence. Each run displays panel progress and exports a
first-image thumbnail, a vertical scroll image and a ZIP with the ordered PNGs.
Layout variants reuse the same box captions and positions. Edit variants reuse
the original reference for every instruction.
Control variants reuse the selected maps. Panels are independent generations,
with no joint attention or guaranteed character continuity. Sampling defaults
and reference requirements match the corresponding single-image examples.

The image-generation Ansible stage installs the selected examples.
You can also save a generated workflow through the authenticated API, for example:

```sh
bazel build //projects/comfyui_tools/workflows:catalog
bazel run //infra/image_gen:comfy -- workflow save \
  "$PWD/bazel-bin/projects/comfyui_tools/workflows/catalog/moss-image/prompt-seq-moss-image.json" \
  --name prompt-seq-moss-image --where local
```

Repeat the save command for other sequence variants as needed. This stages user
workflows without replacing the running rental or changing its startup command.

These are editable examples, not guarantees of exact edits, layout or reference
fidelity. Actual GPU execution and its limitations belong to the
[deployment record](../../infra/image_gen/openspec/changes/archive/2026-12-26-add-moss-image-examples/design.md).

### MOSS storyboards

The Heal installation includes Heal, SFT and Base. Choose the edit checkpoint
in either App to compare the same inputs. The standard MOSS profile supplies
the same Apps with the `-moss-image` suffix and defaults to SFT.

- `prompt-seq-edit-multi-moss-image-heal.app` takes four images in order.
  Supply a setting, a character, a style example and a previous illustration
  or recurring detail. Image 1 determines the output aspect ratio.
  The graph scales image 1 to about one megapixel and images 2–4 to a
  quarter megapixel each. Explain each image's role and name the visible
  details to preserve in the shared instructions. Enter one action
  per line, such as “The traveler reads a map on the bench” and “The traveler
  stands up and points to the mountains.” Each panel uses all four images
  separately through the edit LoRA. The App exports individual PNGs in a ZIP
  and a scroll preview. To carry an approved result into another group,
  select it as image 4. References stay fixed within a run.
- `pose-ref-multi-moss-image-heal.app` renders one panel per skeleton.
  Choose an OpenPose PNG and describe the scene, including the character's
  clothes and any props that need to appear. The SFT pose pass produces
  image 1 for the edit. Supply the character, style and continuity images
  in slots 2–4. Describe which details to transfer while retaining the pose.
  Choose another skeleton for the next panel. The bundled poses guide body
  joints down to the wrists and ankles. Use the same scene description
  across panels and change the action to agree with the skeleton.

Start with the pose App for large changes in stance. In the
[station trial](openspec/changes/archive/2026-12-26-add-moss-reference-storyboards/design.md),
the references alone did not preserve the traveler's outfit. Inspect
faces, hands, props and background geometry before reusing a panel.

## MOSS-Image-heal

The `moss-image-heal` family uses the [Heal INT8 ConvRot checkpoint](https://huggingface.co/KBlueLeaf/MOSS-Image-heal/tree/a639943df44a4f326e95b9c43058ae7e1a0a8f34),
the existing MOSS text encoder and the small FLUX.2 VAE. Start with 1024-square
images, 25 ER-SDE/simple steps and CFG 2.5.

- `txt2img-moss-image-heal` generates one image from a prompt.
- `layout-moss-image-heal` uses the editable bounding-box canvas in Graph Mode.
- `prompt-seq-moss-image-heal` generates independent panels from one prompt
  per nonempty line with optional shared context and negative text. It starts
  from noise.
- `prompt-seq-ref-multi-moss-image-heal` uses two uploaded reference
  images for the initial latent of every panel.
- `edit-moss-image-heal`, `edit-ref-dual-moss-image-heal` and
  `prompt-seq-edit-moss-image-heal` reuse the MOSS editing workflows with Heal.
  For separate reference roles, use the [storyboard Apps](#moss-storyboards).

The text-to-image and prompt-only sequence Apps expose prompt, size and
sampling controls. The storyboard Apps use the first image or pose guide
for framing and expose the references, edit checkpoint and instructions.
The sequence requires the first-party [Prompt Sequence node](nodes/prompt_sequence/README.md).
The [image-generation Ansible profile](../../infra/image_gen/ansible/README.md)
installs the models, node and workflow files.

## Qwen-Image-2.1

The `qwen-image-2-1` profile includes an editable graph and an App for each
workflow:

| Workflow                    | Inputs                                                                                    |
| --------------------------- | ----------------------------------------------------------------------------------------- |
| `txt2img-qwen-image-2-1`    | Scene prompt and output width and height.                                                 |
| `edit-qwen-image-2-1`       | Source image and edit instruction.                                                        |
| `edit-multi-qwen-image-2-1` | Two reference images and an instruction that describes what to use from each.             |
| `prompt-seq-qwen-image-2-1` | One image prompt per nonempty line, optional shared context, and output width and height. |

The graphs start at 1024 pixels, 25 Euler steps, simple scheduling, and CFG 1.
Set CFG above 1 to use the negative prompt. Edit workflows derive the output
aspect ratio from the first reference. Prompt Sequence exports independent
results together. See the [model profile](../../infra/image_gen/tf_setup/README.md#qwen-image-21)
for installation.

### Qwen-Image 2.1 Omni

Select `qwen-image-2-1-omni` with the [Ansible model profile selector](../../infra/image_gen/ansible/README.md#run-the-playbook).
It installs the [ChatR Labs FP8 checkpoint](https://huggingface.co/chatrlabs/Qwen-Image-2.1-Uncensored-Omni-Quantized)
and uses the Qwen-Image 2.1 text encoder and VAE.

The `txt2img`, `edit`, `edit-multi`, and `prompt-seq` workflows and Apps
use the `qwen-image-2-1-omni` suffix. They start at 1024 pixels with 35
ER-SDE steps, simple scheduling, CFG 5, and a single-space negative prompt.

## Ming-Image 0.2 Design

The `ming-image` family provides these editable workflows and matching Apps.

| Workflow prefix                                        | Inputs and result                                                                                                                                                                                   |
| ------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `txt2img`                                              | A design prompt and a 2048 × 2048 canvas by default. Quote the text that should appear in the image. For a transparent background, include `RGBA, 4-channel, transparent background` in the prompt. |
| `ref`, `ref-multi`                                     | An instruction and one or two reference images. In the two-image workflow, describe what to retain from the first image and what to take from the second.                                           |
| `prompt-seq`, `prompt-seq-ref`, `prompt-seq-ref-multi` | One prompt per nonempty line. The reference variants reuse the same selected images across the sequence. The App produces a preview and a ZIP of the PNGs.                                          |
| `dir-seq-ref`, `dir-seq-ref-prev`                      | A folder and a shared edit instruction. The second workflow passes the previous result as a second reference after the first frame.                                                                 |
| `layers`                                               | One source image, the number of desired layers, and a description of what each layer contains. Saves the generated composite first, followed by one RGBA PNG per layer.                             |

Append `-ming-image` to the prefix, and `.app` for the App. Edits and layer
decomposition default to a one-megapixel working canvas based on the source
aspect ratio. Generation and editing use 12 Euler steps and CFG 1. Layer
decomposition uses CFG 2 and the separate Design-Layer checkpoint. The editable
graphs also let you select the bundled INT8 Design checkpoint to reduce
memory pressure.

[Profile installation](../../infra/image_gen/tf_setup/README.md#ming-image-02-design)

## MiniMax H3 Video

- [Text to video](workflows/minimax-h3-video/txt2vid-minimax-h3-video.json)
  starts from an editable example prompt.
- [Prompt sequence](workflows/minimax-h3-video/prompt-seq-minimax-h3-video.app.json)
  takes one shot per nonempty line in a single text box. The first shot starts
  from text. Each later shot uses the preceding shot’s final frame as its
  opening image. Select the installed H3 denoiser in the App.
  One run saves the shots in order as one MP4 with their
  generated audio. Frame count and sampling settings apply to each shot.
  The [editable graph](workflows/minimax-h3-video/prompt-seq-minimax-h3-video.json)
  exposes the loop and the frame connection.
- [Reference prompt sequence](workflows/minimax-h3-video/prompt-seq-ref2vid-minimax-h3-video.app.json)
  takes two uploaded pictures and one shot per nonempty line. Use `<Picture 1>`
  and `<Picture 2>` in the prompts, for example to identify a subject and
  setting. Both pictures guide every shot. From the second shot onward, the
  previous shot’s final frame also anchors the opening frame. The
  [editable graph](workflows/minimax-h3-video/prompt-seq-ref2vid-minimax-h3-video.json)
  exposes the reference and continuity inputs.
- [First and last frame](workflows/minimax-h3-video/video-first-last-minimax-h3-video.json)
  takes two uploaded images. Select one in each labeled image loader and edit
  the prompt to describe the transition. Match the images' aspect ratio to the
  configured canvas.
- [Reference to video](workflows/minimax-h3-video/ref2vid-minimax-h3-video.json)
  starts with two image loaders. Refer to their uploads as `<Picture 1>` and
  `<Picture 2>` in the prompt. The native conditioning node also accepts
  additional image, video, and audio connections. Enable four-step Turbo to
  apply the Ref2VA LoRA and switch from 20 to 4 sampling steps.

The H3 workflows start at 864×480 and save an MP4 with stereo audio at
24 fps. The reference workflows start at 124 frames per shot. The FL2VA workflows start at
107 frames. The deployment profile installs both denoisers, the shared encoder
and VAEs, the Turbo LoRA, and the native ComfyUI workflows.

## Workflow source and generation

The maintained sources are [workflows.jsonnet](workflows/workflows.jsonnet),
model-specific `workflows.libsonnet` files and shared graph/node libraries in
`workflows/internal/`. The sequence transformation is shared across model families.
Connections are declared once; generation derives port metadata and reciprocal
link lists. SDXL model families share one graph builder. Each model profile
assigns filenames to named workflow components, including HiDream's four
text encoders. The rental configuration derives its install list from those
components and any extra downloads. Graph generation also works with model
downloads disabled.

```sh
bazel build //projects/comfyui_tools/workflows:catalog
bazel test //projects/comfyui_tools/workflows:format_test
```

Native JSON is generated beneath
`bazel-bin/projects/comfyui_tools/workflows/catalog/<profile>/` at the documented names.
Edit Libsonnet source rather than generated JSON. The evaluator reads that directory directly.
Ansible and documentation package its contents under their workflow directories. The pinned Jsonnet compiler and
formatter are build tools and are never installed on the rental. To format an
edited source, pass its absolute path to
`bazel run //tools/jsonnet:format -- --in-place /absolute/path/to/source.libsonnet`.

## NoobAI sketch-guided edits

Import `noobai/edit-sketch-noobai.app.json` for a whole-image edit, or
`noobai/edit-sketch-masked-noobai.app.json` to restrict the edit with a painted
mask. Matching `.json` files open in Graph Mode. Both reuse NoobAI XL 1.1 and
the profile's existing Canny ControlNet; no additional weights or node pack is
needed. These are still-image editors, separate from the sequence Apps.

Choose the original picture in **Source image** and an aligned outline drawing
in **Separate sketch**. The source supplies starting pixels; only the sketch
supplies structural edges. Draw the desired final outline, removing obsolete
lines. Arrows, crossed-out parts and written annotations are not edit commands.
Keep both inputs on the same framing and aspect ratio. The output canvas starts
at 1024 square; change its width and height to multiples of eight matching the
source aspect ratio. Source and sketch are resized to that canvas without cropping.

Describe the complete finished image in NoobAI tags, including appearance,
setting and the desired pose. **Denoise** starts at 0.65: raise it for larger
changes or lower it to retain more source composition. **Strength** starts at
0.7 and controls sketch influence; **end_percent** starts at 0.8. Set strength
to zero with the same seed for an unguided comparison. The two Canny thresholds
start at 0.1/0.3; lower them if faint sketch lines are missing. Clear outlines
are the intended input; rough scribbles are not a dedicated scribble-control path.

For the masked variant, open the source loader in **Graph Mode**, use its native
**Mask Editor**, paint the allowed edit area and save the edited input before
running. White permits edits; black preserves the source. Cover both the old
shape and the space the new shape will occupy. An empty mask returns the resized
source unchanged. The same resized mask controls sampling and final compositing,
preserving source pixels wherever it is zero. The unmasked App edits the whole
canvas. Each run saves one PNG with native generation metadata.

Offline graph and deployment checks do not establish sketch fidelity, anatomical
correctness or precise pose edits. GPU inference for these new graphs has not
been performed. Profile selection stages the files through the normal Ansible
deployment; importing an App does not install its model weights.

## NoobAI image sequence App

Import the generated `noobai/image-seq-noobai.app.json` from the workflow build
into ComfyUI. It opens in native App mode with a reference uploader, shared
appearance/style text, an action editor and a results gallery. Use **Graph Mode**
to inspect its editable graph. The App targets frontend 1.57.6, bundled with the
configured ComfyUI v0.44.0. Its `.app.json` filename also identifies it in ComfyUI's
Apps list. NoobAI workflows are saved through the authenticated workflow API after
boot, keeping its startup within the provider limit. The complete catalog remains
generated and importable; model and node installation still uses normal provisioning.
The matching `image-seq-noobai.json` opens the same graph in Graph
Mode. It requires the NoobAI checkpoint, approved SDXL Plus
adapter/CLIP vision weights and the first-party `image_sequence` module; an imported
JSON alone does not install those dependencies. Build with:

```sh
bazel build //projects/comfyui_tools/workflows:catalog
```

Select the main appearance reference and optionally two additional views; keep
unused inputs at `(none)`. These references remain active for the whole sequence.
Use the shared prompt for stable appearance and style. Enter complete desired-image
tags, one image per nonempty line:

```text
standing, snowy park, beside a bench
sitting, snowy park, on a bench
---
standing, library, beside a bookshelf
reading, library, holding an open book
```

The first image in each scene starts from fresh noise. The following images edit
the preceding decoded result at **change strength**, initially `0.6`. Raise it
for larger changes, lower it to retain more composition, and insert `---` for a
new location or camera setup. No page layout, speech bubbles or comic style is
added automatically. Describe the wanted medium in the shared prompt.

**Reference weight** starts at `0.05`; stronger generic SDXL conditioning can
distort NoobAI instead of preserving identity.
Choose dimensions once for the whole sequence. Keep the seed fixed while tuning.
Set **image count** to `1` for a single preview, or `0` for all remaining actions.
For continuation, keep the complete action list, select the accepted preceding
image in **continuation**, and set **start image** to the next action number.
Starting inside a scene requires that image. Starting at a scene boundary creates
a fresh composition. Completed PNGs are saved immediately with grouped ordered
filenames and effective prompt/seed metadata; the App gallery populates on completion.

The default action list demonstrates two scenes with three images each: a robot
raises its hand in a snowy park, then opens a book in a library. Camera, location
and lighting tags repeat within each scene; `---` changes the scene. Keep shared
appearance tags in the shared prompt and describe the complete desired image on
each action line.

The selected run produces one combined GIF and no per-scene GIF files.
**GIF frame duration** defaults to 500 milliseconds per
keyframe. **Interpolation multiplier** defaults to 4x using the repository-pinned
RIFE engine; 1 disables interpolation. Each scene is smoothed separately and the
combined GIF retains hard scene cuts. Original PNGs remain available after
interruption; no partial GIF is published. Partial runs include only new images.

**Control strength** defaults to 0.2 in the App and guides same-scene edits from the preceding
image's Canny edges. Zero disables it. **Control end** defaults to 0.75. Lower the
strength for larger pose changes; edges can resist those changes. New scenes
start without the old scene's guide.

The App starts IP-Adapter reference influence at 0.05 for NoobAI. The generic
SDXL adapter can overwhelm this checkpoint at stronger weights. Shared appearance
tags and previous-image continuation provide additional continuity; exact identity
across fresh scenes and precise pose edits are not guaranteed.

After an authorized NoobAI deployment, use the infrastructure owner's
[in-place update](../../infra/image_gen/ansible/README.md) to install the node,
approved Canny checkpoint, App and RIFE engine. NoobAI defers this node's source
and workflow documents to that stage to keep startup below its payload limit.
The App can also be refreshed through the authenticated workflow API:

```sh
bazel run //infra/image_gen:comfy -- workflow save \
  "$PWD/bazel-bin/projects/comfyui_tools/workflows/catalog/noobai/image-seq-noobai.app.json" \
  --name image-seq-noobai.app --where local
```

The [node contract](nodes/image_sequence/README.md) describes partial runs,
interruption and drift limits. Offline checks verify transitions and saved media.
The [live acceptance](openspec/changes/archive/2026-12-26-add-noobai-image-sequence/acceptance.md)
records the completed two-scene GPU run and its remaining pose/identity limits.

### Reference and scene-composer versions

Two separate native Apps make the different generation strategies explicit:

| App                              | Reused information                                                                 | Generation                                                               |
| -------------------------------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| `ref-seq-noobai.app.json`        | Uploaded references, shared appearance text and preceding pixels within a scene    | Fresh scene starts, then previous-image edits; incrementing action seeds |
| `scene-composer-noobai.app.json` | Fixed character/clothing/style text, per-scene setting and optional installed LoRA | Independent images with a fixed seed and a second latent refinement pass |

Both have matching editable `.json` graphs and six-image, two-scene examples.
Both save PNGs and one combined GIF. Their new presets start with interpolation
disabled; the reference preset also starts Canny at zero to avoid locking the
previous pose. Existing `image-seq-noobai` files remain import-compatible.

The composer adapts the shared-prompt organization and two-pass sampler in the
operator-supplied Tache Scenes Composer, without its external prompt/utility
node packs or preset library. Enter a fixed character description, clothing and
render style. Enter one setting per scene on separate lines, or one setting for
all scenes. Enter one desired-image action per line, using `---` between scenes.
Settings are expanded into the effective prompts before sampling. The default
uses an adult woman in a red coat in a snowy park, then a library.

The optional LoRA selector lists only locally installed weights and defaults to
`(none)`. It installs nothing. The second pass uses the same model, prompt and
seed to resample each first-pass latent at lower denoise; it does not transfer
information between images. Set refinement steps to zero to disable it. Shared
tags and a fixed seed are not an identity lock, and refinement can worsen an image.
This version does not use uploaded reference images. Inspect individual PNGs
before enabling interpolation; smoothing cannot correct missing actions.

## Directory image sequences

Select **Choose folder** in the App or on the graph's Source image folder
node. The browser uploads PNG, JPEG and WebP files directly inside the
selected folder. When the upload finishes, the directory field contains the
uploaded folder's server path. You can also enter an existing path beneath
ComfyUI's `input` directory, such as `frames` for `input/frames`.

Enter one edit instruction for the entire folder, for example “Redraw as a
black-and-white ink illustration, preserving the subject and framing.”
Set the seed, steps, CFG and available strength controls, then run the App.
Use **Swap width and height** to exchange the two dimensions in Apps with
an editable output size. With the default count and order, each direct file
produces one PNG in filename order, ignoring case and using the original spelling to
break ties. Use zero-padded numbers such as `02.png` and `10.png` for
numeric ordering. Animated inputs contribute their first frame.

| Type               | How each file is used                                                                                   |
| ------------------ | ------------------------------------------------------------------------------------------------------- |
| `dir-seq-ref`      | Condition on the current file through the model's reference encoder, style guide or adapter.            |
| `dir-seq-img2img`  | Encode the current file as the starting latent. Denoise controls how far the result can depart from it. |
| `dir-seq-ref-prev` | Condition on the current file and, from the second frame onward, the preceding generated result.        |

In the Krea 2 reference Apps, write `Picture 1` for the current file.
In `dir-seq-ref-prev-krea-2`, `Picture 2` is the preceding generated
image from the second frame onward. For example, “Redraw Picture 1 in ink.
Keep its subject and framing. When Picture 2 is present, match its line weight.”
The img2img App takes its starting canvas directly from each file.

Each supported type has an editable graph and a matching App, for example
`qwen/dir-seq-ref-prev-qwen.app.json`. The profile's workflow list in
[models.json](workflows/models.json) identifies the available combinations.

## Prompt sequences

Both text and folder sequences expose **max_count** and **order**.
Leave the count at zero for all entries. With a limit of two, **sequential**
uses the first two nonempty prompts or the first two filenames in alphabetical
order. **random** draws up to two entries without replacement on each run.
Numbering, feedback and exports follow the selected order.

The [Prompt Sequence node](nodes/prompt_sequence/README.md) uses ComfyUI's native
multiline text box. Select `line` and enter one prompt per line; blank and
whitespace-only lines are ignored, so they can separate prompts visually.
Select `blank line` only when each panel description spans several lines.
The sequence node also contains a shared `negative_prompt` text box. In the
Juggernaut, Flux Base and Qwen sequence workflows, its value
applies to every panel and is not split into lines or combined with positive
context. The generated sequence graphs connect it to the model's native negative
encoder, replacing the separate editable negative-prompt box. Juggernaut retains
its existing negative default; Flux and Qwen start empty. The encoder remains
in the graph to provide conditioning to the sampler.

Earlier saved nodes retain their first four input positions and
their prompt/filename output slots; an omitted negative prompt defaults to empty.
For Flux/Qwen, shared context describes image 1
as the character and image 2 as style. Juggernaut's native sequence uses shared textual character and style descriptions;
its style-sequence variant also reuses one reference image for style. Run a `prompt-seq` workflow once for
sequential panels named `comic_<run UUID>_001`, `comic_<run UUID>_002`, and so on.
Each prompt-sequence run has a unique prefix, including repeated runs with identical
text. App Outputs includes the first generated image as a standalone thumbnail
and a vertical scroll PNG. The panel number, original filename, and individual
sequence prompt appear above each panel in the scroll PNG. Select the ZIP in
the output history and use Download, or choose Download all for the run.
The ZIP contains the original PNGs,
`prompts.json` with expanded prompts and the shared negative prompt,
`api.json` with the submitted node settings, and `workflow.json` or
`workflow.app.json` when the client submits an editable graph. It includes
available file-backed references. After extracting it, open `index.html`
to browse the full-size images in order.

Anima, Krea 2 Turbo and MOSS-Image-heal each offer these four sequence Apps, with the model name
in place of `<model>`.

| App filename                                  | Starting image for each prompt                                                      |
| --------------------------------------------- | ----------------------------------------------------------------------------------- |
| `prompt-seq-<model>.app.json`                 | Fresh noise for every panel                                                         |
| `prompt-seq-img2img-<model>.app.json`         | The same uploaded source image for every panel                                      |
| `prompt-seq-ref-multi-<model>.app.json`       | A blend of the same two uploaded images for every panel                             |
| `prompt-seq-img2img-chained-<model>.app.json` | Fresh noise for the first panel, the preceding generated image for each later panel |

Reference Apps center-crop uploads to the chosen canvas. The multi-reference
App blends the encoded latents, with 0.5 giving both images equal weight.
Lower denoise retains more of the starting image. The chained App uses the
same seed throughout and applies its denoise control from the second panel.
The control accepts hundredths, such as `0.95`.

The sequence remains one native job. The sampler displays `Panel 2 of 3`
alongside its step progress. Native list mapping reuses the shared conditioning
in the independent still sequences. The nodes use ComfyUI's installed libraries.
The `JSON` separator remains available for lists saved by the former custom editor.

Use `gif-img2img-chroma-hd` to animate from an initial image, with one
prompt per generated frame in the same multiline box. Each decoded image is VAE-encoded for the
next img2img step. The result is one looping GIF and a native frame batch; start
at denoise 0.45 and 6 fps. This makes discrete chained images without motion
interpolation. The [GIF node](nodes/chained_img2img_gif/README.md) documents
timing and output behavior.

For controlled frame edits, choose `frame_source=original` and
`frame_seed_mode=fixed`; each pose then starts from the same reference and
noise. Chroma, HiDream and Qwen each have an `gif-img2img-masked` variant
with an adjustable soft edit rectangle. Qwen's GIF paths re-encode the preceding decoded image in the native
instruction-based edit encoder when `frame_source=previous`; original mode
keeps the initial reference for independent edits. Identical first/last pose
prompts provide a controlled loop boundary with original-reference/fixed-noise
sampling. These workflows still require visual motion evaluation.

For Qwen animation, start with `edit-keyframe-qwen` or
`keyframe-seq-qwen`. Both edit a crop independently from the shared original,
then feather the edited crop onto the original scene. The crop's X/Y controls
also position the composite; include the old and desired hand positions inside
the crop. The separate movement rectangle controls which part of that crop is
blended back; include both old and intended hand positions inside it, away from
its feathered boundary. Qwen receives only the crop as its image reference.
The crop is sampled without a latent noise mask. The raw crop and final PNG
are both saved for inspection. Original scene pixels outside the movement area
are retained before image encoding, but the workflow cannot guarantee a correct
pose or alignment inside it. Reject edits that cross or misalign with the mask.

The initial crop/full-scene-reference trial produced redraw and seams. A later
single-reference localized press with a narrower composite was steadier;
a precise hand lift remained unreliable. These are inspectable still-edit tools,
not a validated natural-petting animation preset.

For rough-pose repair, use `edit-pose-qwen`: image 1 is a roughly composed
target frame and image 2 is the original appearance reference. Supply equally
sized, aligned images with only one hand in the guide. The prompt assigns pose
to image 1 and appearance to image 2. The guide is scaled to about one megapixel
with its aspect preserved and dimensions rounded to eight-pixel steps. Sampling
starts at denoise 0.7 to retain visible guide geometry. The guide determines the
sampling canvas;
the output is restored to the original dimensions, and a feathered region is
composited onto the original. Shared X/Y and width/height controls keep the crop,
composite and mask matched; the region must include old and target
poses plus the exposed background. Inspect both the full repair and composite.
This supplies visible geometry but does not enforce the pose or temporal
consistency. Evaluate a single repaired pose before producing a sequence.

The four-edit rough-pose trial preserved a lifted hand and improved its anatomy
at denoise 0.7, but retained rough background placeholders. Full-denoise repair
returned to the original contact pose; reversing the reference order produced a
waving gesture. A separate background-only masked repair removed most gray fill
while preserving all pixels outside its mask, but left a cutout artifact and
changed the plush top. No finished frame or GIF passed visual acceptance. Avoid
large flat placeholders in guides; repairing anatomy and rebuilding vacated
background may require separate, independently inspected edits.

A later [photographic-guide trial](openspec/changes/archive/2026-12-26-add-parallel-evaluations/design.md#photographic-pose-guides-and-visible-motion)
uses image-editor-prepared background/hand layers and FFmpeg to construct target
poses, then refines every selected pose with Qwen and interpolates with RIFE.
Increasing the guide's hand travel from 14 to 154 pixels makes the movement
visible. Five inspected Qwen poses produce a 64-frame loop, but the forearm still
deforms unnaturally and textures vary. Lowering denoise from 0.7 to 0.45 removes
an extra digit in one pose but does not repair another pose's artificial skin
texture. These are case-specific findings, not new defaults or a validated
natural-animation preset. Guide preparation is a separate image-editing step;
the complete process is not solely Qwen and RIFE.

For structural references, first use `reconstruct-sketch-qwen` with a coherent
target sketch as image 1. It produces a raw full-frame reconstruction from that
single reference. Then use `edit-structure-qwen`: image 1 remains the sketch
and image 2 adds the original appearance photograph. Both graphs share the
prompt, blank negative text, seed 42, 40 steps, CFG 4 and full denoise. Both
retain normal native semantic and VAE reference conditioning on both branches.
The sketch determines the sampling canvas. Compare raw outputs to distinguish
sketch comprehension from competition with the appearance reference.

The structural-reference workflow also restores the original dimensions and
saves an optional feathered composite onto the original. Inspect its raw output
first. Earlier exports used the opposite reference order; import the corrected
graph and assign the inputs using their titles. Native conditioning has no
separate ControlNet strength and does not guarantee pose or identity preservation.
Use the [prepared sketch and comparison procedure](evals/plush_petting/README.md).

The earlier structural-reference trial followed the moved-hand outline closely, but
raised the plush into the palm instead of preserving a gap. Full-scene edges
introduced a dark smear; geometry-only conditioning lost the pose, and a white
sketch produced a doubled hand. None of the four outputs passed finished-frame
acceptance. This remains an experimental guide workflow; no usable petting GIF
was obtained. Subsequent input review found conflicting head contours in the
scene sketch. In the [corrected-guide GPU trial](openspec/changes/archive/2026-12-26-add-parallel-evaluations/design.md#retained-gpu-trial),
the sketch-only default reconstructs a clear hand gap and a coherent scene.
Adding the original photo restores its appearance but introduces unwanted crown
folds. These results demonstrate useful guidance, not a finished petting animation.

Inspect each pose before loading selected, equally sized PNGs into
`gif-keyframe-qwen`. This model-free workflow combines three approved poses,
optionally reverses them back to the first pose, and uses the existing RIFE
engine at 1x (disabled), 2x, 4x or 8x. Reversal closes the loop; interpolation
smooths accepted poses and cannot repair malformed hands. The assembly node
also accepts any native IMAGE batch of 2 to 128 keyframes. Each input is retained
as a PNG. The older chained Qwen GIF workflows remain available for comparison.

The image-generation Ansible deployment packages the selected node sources and
workflow files through Bazel and installs them with the shared `comfyui_tools` role. This project
does not own the upstream ComfyUI CLI, server image or infrastructure state.

## Offline validation

```sh
bazel test //projects/comfyui_tools/nodes/prompt_sequence:prompt_sequence_test
bazel test //infra/image_gen/tf_setup:tf_tests.test_test
```

These checks exercise node behavior and Terraform's packaged workflow inputs.
Prompt editing uses the standard ComfyUI text widget. The packaged browser
controls add folder upload and resolution swapping. Live browser and GPU
acceptance exercises the installed frontend and GPU image quality.

## Continuous experiments

The [experiment runner](docs/experiments.md) maintains a configurable owned job
buffer on an existing endpoint. External producers supply arbitrary native
workflows and meaningful variations. It preserves original media, workflow
snapshots, hashes and a resumable private journal, with no instance lifecycle
operations. The [image generation skill](skills/repo-image-gen/SKILL.md)
covers queue observation, feedback and result review.

## Evaluations

The evaluator runs independent, bounded rental workloads using the existing
Vast SDK and ComfyUI CLI. Reusable [cases](evals/README.md) include the supplied
thorn-landscape artwork prompt/reference and the plush-petting GIF reference.
[Infrastructure composition](../../infra/image_gen/evals/README.md) owns the
run matrix, credentials, limits and final/manual cleanup targets. No personal
Terraform state is read or changed. All executable code stays in this project.

Matrix groups expand hardware/model/workflow/case coordinates. All compatible
workflows, cases and seeds sharing a hardware/model profile reuse one rental.
Each rental starts as soon as its own endpoint is ready, keeps native jobs queued
ahead of retrieval and releases capacity as soon as all its configured outputs
are downloaded. Local media validation follows
deletion. Inputs, native workflows, fixed seeds, model definitions, timings,
output hashes and cleanup status are retained in private run artifacts.
Artistic quality and reference adherence remain separate, unscored review
criteria; execution success is not a quality verdict.

For repeated iterations, retain the first run with `--cleanup=false`, then pass
`--reuse-run /absolute/path/to/that/run --cleanup=false`. Reuse requires matching
declared installations, recorded provisioning fingerprints and exact live
ownership; it never allocates a fallback. Fingerprints cover installed node
source and requirements contents, runtime settings and the startup template.
Runs without fingerprints cannot be reused.
Each iteration records new cases, workflows and sampling in a separate result
directory while preserving the original instance and prior results. Retention
continues billing outside controller deadlines; release requires explicit cleanup.

Loopback E2E checks exercise matrix pooling, offer reuse, namespace exclusion
across output directories, duplicate-seed rejection, parallel completion,
failures, interruption, lost
creation acknowledgments, cleanup recovery and the real authenticated CLI's
upload/conversion/native-queue/download path, plus descendant cancellation. They never rent capacity or prove
GPU model quality. Generated graphs declare case inputs in each node’s
`properties.evaluation` array. Each entry identifies the corresponding native
widget’s role, such as `prompt`, `reference_1`, or `denoise`. Empty entries
preserve the graph default. The evaluator checks the selected graph’s bindings
against the case and requested sampling overrides before allocating a rental.
The authenticated CLI bridge requires Linux procfs.
