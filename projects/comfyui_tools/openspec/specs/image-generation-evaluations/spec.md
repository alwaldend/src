# image-generation-evaluations Specification

## Purpose

Bounded evaluation workers compare ComfyUI workflows on rented GPUs and retain
the inputs and outputs needed to review results.

## Requirements

### Requirement: Independent bounded evaluation workers

The evaluation command SHALL expand compatible hardware/model/workflow/case matrix groups before allocation and bound rental concurrency. It SHALL reuse one rental for all workloads sharing the same hardware and model profile, including multiple workflows, cases and seeds. Each ready rental SHALL immediately queue its assigned work, retrieve completed results and be destroyed independently after all its assigned results are downloaded when automatic cleanup is enabled. It SHALL preserve primary and cleanup failures and SHALL NOT mutate the personal rental.

#### Scenario: Different readiness times

- **WHEN** one rental becomes ready while another is booting
- **THEN** its workload, download and destruction SHALL proceed without a barrier

### Requirement: Recoverable rental ownership

The runner SHALL journal intended labels before creation and record confirmed instance identities. Cleanup SHALL verify exact ownership and confirmed absence. The final sweep and standalone cleanup command SHALL destroy every instance in the exact configured evaluation label namespace, regardless of age or run identifier. They SHALL preserve ordinary rental labels and verify that no matching instances remain. Every normal or cancelled run SHALL execute that sweep by default. An explicit cleanup=false run option SHALL skip both per-rental destruction and the final sweep on every outcome, report cleanup_skipped=true and cleanup_confirmed=false, and retain instance identities for the standalone cleanup command.

#### Scenario: Uncertain creation or lost controller

- **WHEN** creation acknowledgment is lost or the controller terminates
- **THEN** reconciliation SHALL discover the exact labeled rental and cleanup SHALL remain possible without touching unrelated instances

### Requirement: Repeatable cases and honest quality evidence

The two operator-approved cases SHALL include their exact prompts, references and review criteria. Results SHALL include effective workflows, seeds, model/source identities, timings, media and cleanup status. Artistic and semantic scores SHALL remain unscored until actually assessed.

#### Scenario: Valid media with poor subject adherence

- **WHEN** inference returns a valid image or GIF that fails its artistic or motion criteria
- **THEN** the report SHALL distinguish execution success from quality acceptance

### Requirement: Controlled frame comparisons

GIF sampling SHALL support original-reference or previous-frame latents and fixed or incrementing frame seeds. Saved nodes without these controls SHALL retain their previous behavior. Masked workflows SHALL take a bounded, feathered edit region from the selected case. Qwen frame workflows SHALL preserve native reference-image and prompt conditioning. The selected experiment SHALL compare multiple settings while reusing each model rental.

#### Scenario: Repeated reference pose

- **WHEN** the operator selects original-reference latents, fixed noise and identical first/last pose prompts
- **THEN** those frames SHALL use the same initial reference and seed, without recursively accumulated changes

#### Scenario: Explicit retention for workflow debugging

- **WHEN** the operator runs with cleanup=false and work succeeds, fails or is cancelled
- **THEN** the run SHALL retain its allocated rentals and the standalone cleanup command SHALL still remove all matching rentals when explicitly invoked

### Requirement: Native decoded image compatibility

The GIF node SHALL use ComfyUI's native decoded-image normalization, including the single-frame temporal layout used by Qwen's VAE. It SHALL convert frames to a NumPy-compatible CPU representation before GIF serialization.

#### Scenario: Temporal VAE output

- **WHEN** a frame decoder returns a single-frame five-dimensional tensor
- **THEN** GIF output SHALL contain one image per prompt with ordinary image dimensions and no extra temporal axis

### Requirement: Explicit retained-run reuse

The run command SHALL accept an explicit previous retained-run directory only
with cleanup disabled. It SHALL match selected hardware/model installations,
provider endpoint and namespace, validate distinct retained instance identities
and exact live ownership, and compare nonempty fingerprints of the compiled
provisioning inputs before accepting reuse. It SHALL reject missing, stopped or incompatible instances
without allocating replacements or deleting rentals. New prompts, cases,
workflows and sampling settings SHALL receive independent result directories
with provenance back to the retained rental. Active work SHALL retain bounded
deadlines and ownership monitoring; retention SHALL NOT imply a spending timer.

#### Scenario: A second artistic iteration

- **WHEN** a retained installation matches the selected model and hardware and the operator supplies revised cases or sampling
- **THEN** the new run SHALL execute on the same instance without searching offers, allocating, reinstalling or overwriting prior results

#### Scenario: Incompatible or lost retained installation

- **WHEN** the prior journal names a foreign, duplicated, released, absent, stopped or differently provisioned instance
- **THEN** the command SHALL fail before workload execution and SHALL leave account resources unchanged

#### Scenario: Changed installed source or requirements

- **WHEN** the worker release, selected first-party node contents, requirements, effective runtime or startup template differ from the prior installation, or the prior journal lacks its fingerprint
- **THEN** reuse SHALL fail before execution without changing account resources, while identical contents at another local path and unused model-specific source changes SHALL remain compatible

### Requirement: Inspectable Qwen keyframe animation

Qwen keyframe workflows SHALL edit a crop through the native image-edit encoder
and composite it back onto the original photograph. Crop placement SHALL use the
same coordinates for extraction and compositing. Independent keyframe generation
SHALL preserve the original reference and fixed sampling seed. Raw edited crops
and composited PNGs SHALL be available for visual review before GIF assembly.

#### Scenario: Approve poses before animation

- **WHEN** the operator selects a batch of 2 to 128 approved keyframes
- **THEN** the assembly node SHALL retain each source PNG, optionally traverse the
  poses back to the first, and write one looping GIF through the existing writer
- **AND** optional interpolation SHALL reuse the existing RIFE engine without
  running diffusion again

#### Scenario: Invalid playback settings

- **WHEN** the batch, timing, interpolation mode or filename prefix is invalid
- **THEN** assembly SHALL fail before writing any files

### Requirement: Qwen rough-pose repair

The pose-guide workflow SHALL use a rough target frame and a separate original
appearance reference through the native Qwen multi-image encoder. Its prompt
SHALL assign geometry to the rough frame and appearance to the original. It
SHALL retain the full generated repair and a region-composited original-size
image for visual acceptance before animation.

#### Scenario: A roughly lifted hand

- **WHEN** the operator supplies an aligned rough pose and original photograph
- **THEN** sampling SHALL use the rough frame's canvas and both references
- **AND** the workflow SHALL restore original dimensions and composite only the
  selected feathered region onto the original, without claiming pose acceptance

### Requirement: Native structural-reference editing

The structural-reference workflow SHALL use a coherent target sketch as image 1
and the original appearance photograph as image 2 through the native Qwen encoder.
The sketch SHALL determine the sampling canvas; the original SHALL determine
restored dimensions and the optional compositing destination. Both conditioning
branches SHALL retain both native semantic and VAE reference paths. Full
generated and composited PNGs SHALL remain inspectable.

#### Scenario: Guide used only for geometry

- **WHEN** the operator supplies a target sketch and an original photograph
- **THEN** the workflow SHALL composite the repaired region onto the original
  photograph rather than the sketch
- **AND** the workflow SHALL require no separately downloaded ControlNet model

#### Scenario: Isolate sketch comprehension from appearance references

- **WHEN** the operator runs the sketch-reconstruction baseline and then adds
  the appearance reference through the structural-reference workflow
- **THEN** both SHALL use the same sketch, prompt, blank negative text, seed,
  sampling settings and sampling canvas
- **AND** the baseline SHALL require no original photograph and save the full
  generated image without compositing
- **AND** acceptance SHALL compare raw outputs for hand anatomy, one head outline
  and a visible hand/head gap before any optional compositing or interpolation

### Requirement: Profile-selected evaluation modules

The evaluator SHALL select a versioned worker and pass the model profile at startup. The image SHALL enable only the selected modules. The reuse fingerprint SHALL cover the release and selected profile inputs without including credentials.

#### Scenario: Model profiles select different modules

- **WHEN** a Juggernaut evaluation and a NoobAI evaluation are prepared
- **THEN** both installations SHALL include Prompt Sequence, and only the NoobAI installation SHALL include Image Sequence

#### Scenario: Secure the rental endpoint

- **WHEN** the rental has an assigned public IP and mapped SSH port
- **THEN** the controller SHALL deliver a Vault-issued Alwaldend IP certificate and bcrypt login over verified SSH
- **AND** clients SHALL verify the endpoint using the Alwaldend server issuer

### Requirement: Workflow-declared evaluation inputs

The evaluator SHALL apply case inputs through the roles declared in the generated graph. Unsupported case or sampling inputs SHALL fail during offline preflight.

#### Scenario: Editable dimensions equal a reference crop

- **WHEN** an editable canvas and a fixed reference crop both start at 512 pixels wide
- **THEN** the evaluator SHALL resize the declared canvas while preserving the crop

### Requirement: Resolved worker compatibility

Reuse checks SHALL depend on the resolved installation of the selected profile and SHALL ignore formatting and settings that do not affect that installation.

#### Scenario: Equivalent configuration

- **WHEN** only formatting or an unrelated profile changes
- **THEN** the retained installation is eligible for reuse

### Requirement: Rental authentication lifetime

The evaluator SHALL check fresh issuance access before paying for each rental and use a fresh session to request its certificate. It SHALL generate temporary web credentials for client requests and deliver only the password verifier to the installer.

#### Scenario: Queued rental

- **WHEN** the next rental starts after the first token expires
- **THEN** it can obtain a certificate without the initial session or a personal login

#### Scenario: Lost issuance access

- **WHEN** the controller cannot confirm permission to issue a certificate
- **THEN** it skips the paid create request and reports the failure
