## ADDED Requirements

### Requirement: Native USO and UMO-UNO reference workflows

USO SHALL provide subject, style and combined subject/style reference workflows
and a prompt-sequence variant of each. UMO-UNO SHALL provide single and multiple
identity-reference workflows and a sequence variant of each. Graphs SHALL use
the publisher's native ComfyUI conditioning, matching declared model components,
fresh starting latents and editable image dimensions. Existing workflow
contents SHALL remain unchanged.

#### Scenario: Reference-guided panel sequence

- **WHEN** the operator supplies the required reference images and nonempty prompt lines
- **THEN** each line SHALL reuse those original references and produce a separately numbered image in the same uniquely named media group
- **AND** USO style references SHALL pass through its SigLIP/projector branch while UMO-UNO SHALL preserve identity reference ordering without claiming style isolation

### Requirement: Additional approved model families

NoobAI and Illustrious SHALL provide SDXL generation, img2img, style and
multi-reference workflows with matching sequence variants through shared graph
construction. HiDream-I1 Full SHALL provide native generation, img2img, style,
sequence and chained GIF workflows with its full denoiser, four matching text
encoders and VAE. Existing workflows SHALL retain their settings and graph
contents. These additions SHALL NOT rent or deploy an instance.

#### Scenario: Profile-specific model roles

- **WHEN** each approved profile is generated and packaged offline
- **THEN** every loader SHALL select that profile's declared asset, references SHALL use a compatible patcher or adapter, and the offline fixture SHALL verify all native outputs without a live rental

### Requirement: Grouped panel progress and unique runs

Prompt sequences SHALL remain one native ComfyUI job and media group. The
sampler SHALL display the current panel and total through native progress text.
Each execution SHALL create a unique shared filename prefix while retaining
ordered panel suffixes. Unchanged text queued again SHALL receive a new run
identity and fresh counter. Existing prompt/filename/negative slots SHALL remain.

#### Scenario: Repeated grouped generation

- **WHEN** the same three-panel workflow is queued twice
- **THEN** each run SHALL remain one job with three grouped outputs, its own filename prefix and a counter from panel 1 of 3 through panel 3 of 3

### Requirement: Chained img2img GIF

The full Chroma profile SHALL provide a chained image-to-image GIF workflow using
one prompt per frame. Each generated latent SHALL become the next frame's input.
The output SHALL be a looping GIF at the configured frame interval, with one
generated frame per prompt and no new external dependency.

#### Scenario: Ordered frame feedback

- **WHEN** a reference image and three frame prompts are supplied
- **THEN** the workflow SHALL sample three frames in order, feeding each result into the next sample, and save one three-frame GIF

### Requirement: Full Chroma1-HD workflows

The chroma-hd profile SHALL provide text-to-image, image-to-image, style-reference,
prompt-sequence and style-prompt-sequence graphs using its configured full
checkpoint, FP16 T5 encoder and matching VAE. Native graphs SHALL start at
40 Euler/beta steps and CFG 3; style graphs SHALL use the already approved
RES4LYF Chroma patcher and guide with 40 RES 2M/beta57 steps and CFG 3.
Both sequence graphs SHALL connect the shared negative prompt. Archived Flash
graphs SHALL retain their existing model names, sampling settings and links.

#### Scenario: Full checkpoint and ordered panels

- **WHEN** the selected HD profile is built and three nonempty panel lines are supplied
- **THEN** generated graphs SHALL reference the selected model files and map one ordered output filename per panel while sharing the scalar negative prompt

#### Scenario: Style reference

- **WHEN** the HD style workflow is selected
- **THEN** the reference latent SHALL feed the approved style guide and the model SHALL pass through ReChromaPatcher before fresh-noise sampling

### Requirement: Generated workflow catalog

The Jsonnet families SHALL determine the complete set of workflows in the generated
catalog directory. Installation SHALL retain the profile's selection from this
catalog. Documentation SHALL publish the generated files at their model-relative paths.

#### Scenario: Adding a workflow to an existing family

- **WHEN** a family defines another workflow and the catalog is built
- **THEN** its native graph SHALL be available to the evaluator and documentation under that family's directory
- **AND** profile installation SHALL include it only when the deployment selection requests it

### Requirement: Consistent workflow names

Workflow files SHALL use <type-and-qualifiers>-<profile>.json within their model directory.
Infrastructure and documentation SHALL reference the same names. Renaming the
existing Flux, Qwen and Chroma documents SHALL preserve their graph contents.

#### Scenario: Named workflow selection

- **WHEN** a configured profile is staged
- **THEN** its saved workflow names SHALL match the checked-in files and documented purposes

### Requirement: Juggernaut generation workflows

Juggernaut workflows SHALL load the approved all-in-one checkpoint with
CheckpointLoaderSimple, use its CLIP encoders and VAE, and provide text-to-image,
image-to-image, prompt-sequence, style-reference and style-prompt-sequence paths.
Sequence paths SHALL reuse the existing prompt-list node and paired filenames.

#### Scenario: Reference style and a new scene

- **WHEN** the style-reference workflow is selected
- **THEN** its reference latent SHALL feed the approved RES4LYF style guide, its model SHALL pass through ReSDPatcher, and sampling SHALL start from fresh latent noise

#### Scenario: Offline checks

- **WHEN** source validation runs
- **THEN** it SHALL NOT access a rental or private prompts/images and SHALL NOT claim GPU execution or reference-style quality acceptance

### Requirement: Several character and style references

Juggernaut SHALL provide multi-reference and multi-reference-prompt-sequence
workflows using the approved SDXL Plus IP-Adapter and CLIP-ViT-H encoder. Three
reference inputs SHALL contribute to one conditioning batch; the sequence SHALL
reuse that conditioning for each nonempty prompt line. Native KSampler settings
and model loading SHALL be reused. Reference conditioning SHALL NOT be presented
as guaranteed identity preservation or isolation of every subject in an image.

#### Scenario: Several references for a panel sequence

- **WHEN** three reference images and two nonempty prompt lines are supplied
- **THEN** the graph SHALL share all references across two ordered panel generations

### Requirement: Shared sequence negative prompt

Every prompt-sequence workflow with negative conditioning SHALL expose a shared multiline negative prompt
in Prompt Sequence. Its scalar output SHALL feed the existing model-specific
negative text encoder through a converted input instead of a separate editable
negative-prompt box. New workflows SHALL retain their existing negative defaults.
The node SHALL preserve its first four widget positions and its prompt/filename
output slots, and SHALL accept an omitted negative prompt as empty text.

#### Scenario: One negative prompt for several panels

- **WHEN** a sequence contains two nonempty panel lines and a multiline shared negative prompt
- **THEN** it SHALL produce two ordered positive prompts and filenames, and one unchanged shared negative text value

#### Scenario: Existing saved input

- **WHEN** a saved node supplies only the original four inputs and uses the original two output slots
- **THEN** its panel and filename outputs SHALL retain their meaning and the additional negative output SHALL be empty

### Requirement: Native FLUX.2 dev guidance

The FLUX.2 dev 32B workflows SHALL use the requested FP8 model, local Mistral
encoder and matching VAE with native BasicGuider, FluxGuidance, Flux2Scheduler
and Euler sampling. Three reference images SHALL contribute native VAE latents
to every panel in the multi-reference sequence. The guidance-distilled path
SHALL NOT imply that an unconnected negative-prompt output affects sampling.

#### Scenario: Three references and ordered panels

- **WHEN** the operator supplies three references and several nonempty scene lines
- **THEN** the sequence SHALL generate one panel per line using all three references and the same native guidance settings

### Requirement: HiDream img2img prompt sequence

The HiDream image-to-image prompt sequence SHALL compose the existing native
four-encoder img2img graph with the shared Prompt Sequence helper. Every prompt
SHALL use the same original reference latent, shared negative text, per-panel
progress and unique grouped PNG filenames. Existing sampling and size controls
SHALL remain editable, and existing HiDream workflow contents SHALL be preserved.

#### Scenario: Independent variations of one reference

- **WHEN** the operator selects a reference and enters several nonempty prompt lines
- **THEN** the workflow SHALL sample one independent image per line from that original reference without previous-frame feedback

### Requirement: NoobAI img2img prompt sequence

The NoobAI image-to-image prompt sequence SHALL use the same original reference
for every nonempty prompt line and save separate PNG images in one native job.
It SHALL retain ordinary img2img size and sampling controls, shared negative
text, per-panel progress and unique grouped filenames, without frame feedback
or GIF assembly.

#### Scenario: Several variations of the same reference

- **WHEN** the operator selects a reference and supplies three nonempty prompt lines
- **THEN** the workflow SHALL produce three independent img2img outputs from that reference with the same configured denoise and shared negative text

### Requirement: Reusable authoring and native outputs

Workflow source SHALL use shared Libsonnet construction and model-specific
composition. Bazel SHALL generate the existing native JSON names and paths.
The migration SHALL preserve parsed workflow contents, including model settings,
editor layout, IDs, widget metadata and connections. The generated JSON SHALL be
the artifact consumed by infrastructure and documentation; Jsonnet SHALL run
only in the build environment.

#### Scenario: Authoring-only migration

- **WHEN** the fourteen existing workflow definitions are generated
- **THEN** each generated native document SHALL equal its recorded pre-migration JSON value

### Requirement: Type-first names and directory sequences

Workflow names SHALL identify type, behavior qualifiers and model in that order.
An App SHALL append `.app` before the JSON extension.

#### Scenario: A directory supplies the sequence

- **WHEN** an operator selects a directory and supplies one shared prompt
- **THEN** the graph SHALL process its still images in alphabetical filename order
- **AND** use each current image as reference conditioning or as the img2img starting image according to the selected workflow
- **AND** a previous-reference variant SHALL condition the first result on the current file alone and each later result on both its file and the preceding generated image.

#### Scenario: Applying one edit to a local folder

- **WHEN** an operator chooses a local folder in a directory workflow or App
- **THEN** the browser SHALL upload its supported direct image files and select the completed upload for the run
- **AND** the same editable instruction and sampling settings SHALL apply to each source image, with the applicable strength controls exposed in the App.

#### Scenario: Swapping an App's output orientation

- **WHEN** an App exposes both output dimensions and the operator selects Swap width and height
- **THEN** the two visible values SHALL exchange places and the next run SHALL use those values.

#### Scenario: Choosing sequence length and order

- **WHEN** an operator supplies ten entries and sets a limit of two
- **THEN** only two entries SHALL reach generation, either the first two in sequence or two sampled without replacement in random order
- **AND** a zero limit SHALL include every entry, with sequential order by default
- **AND** prompts, filenames, progress, previous-frame feedback and exports SHALL follow the selected order.
