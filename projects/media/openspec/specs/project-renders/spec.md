# Render assets and evidence

## Purpose

Own reusable render assets, controlling references, and evidence that binds
review claims to candidate bytes. This baseline was observed at repository
revision `550d7e79` on 2026-09-08. Sources are the
[Media README](../../../README.md),
[Reimu Fumo README](../../../reimu_fumo/README.md),
[review contract](../../../reimu_fumo/assets/review_contract.json),
[donor manifest](../../../reimu_fumo/assets/donors/a202/MANIFEST.md),
[failure-evidence documentation](../../../reimu_fumo/assets/failure_evidence/README.md),
and [validation targets](../../../reimu_fumo/BUILD.bazel).
The [acceptance record](../../changes/archive/2026-12-28-tailor-reimu-temple-hair/review.md)
identifies the reusable Reimu file. The Sisyphus stage can be opened and
animated independently.

## Requirements

### Requirement: Bind controlling references and review configuration

The Reimu review contract SHALL identify exact reference and landmark bytes
and define fixed review cameras and reviewer policy. Canonical front and turn
references SHALL control variant proportions and depth, with physical and
supporting references retaining the authority documented for each.

#### Scenario: Validate the review packet

- **WHEN** the review-evidence integrity test examines the checked-in contract
- **THEN** it checks the contract identity, reference and landmark hashes and sizes, fixed views, camera settings, and reviewer policy

### Requirement: Preserve the rejected state of historical material

The tracked A202 derivative SHALL remain labeled as a rejected technical parts
donor. Historical failure images SHALL remain labeled as rejected evidence
whose candidate bytes are unpublished and whose renders are not independently
reproducible from that packet.

#### Scenario: Reuse donor parts

- **WHEN** an author selects material from the tracked A202 donor
- **THEN** its presence in the repository confers no visual baseline, acceptance pass, or inherited criterion pass

### Requirement: Verify durable evidence bytes

The evidence integrity tests SHALL compare committed model and image bytes
with manifest hashes and byte counts. The sanitized donor's Blender audit
SHALL check the committed file for the declared privacy, dependency, rig, and
camera constraints.

#### Scenario: An evidence image changes without its manifest

- **WHEN** a committed evidence image's bytes no longer match its recorded digest or size
- **THEN** the corresponding packet integrity test fails

### Requirement: Keep unfinished candidates separate from accepted assets

Working candidates and intermediate renders SHALL remain under ignored
`out/reimu_fumo_finish/`. A reusable Reimu asset target SHALL be added only
after a candidate passes its visual, structural, animation, and exact-byte
delivery gates; historical rejected packets SHALL retain their actual state.

#### Scenario: A working render exists in scratch

- **WHEN** a candidate or render has been written under the ignored working directory
- **THEN** its existence alone does not establish durable evidence or acceptance

### Requirement: Provide the Series of Tubes scenes

Media SHALL include an editable Blender asset with realistic and engraved treatments of the reference's layered, corroded pipework inside Lain Iwakura’s left eye. Both scenes SHALL open on the pipework and include a second camera for the hand-framed portrait. The Blender file SHALL include the resources needed to render both views.

#### Scenario: Render the realistic eye

- **WHEN** an artist selects `Series of Tubes | Realism` and renders its active camera
- **THEN** the original realistic scene shows a wet eye with a round iris around a four-sided pupil
- **AND** torn iris tissue overlaps a corroded foreground elbow, with the wound bed visible between the pipes
- **AND** the fingers enter along all four edges of the image without obscuring the iris
- **AND** the opening fills about a fifth of the frame width, with a teal foreground elbow, an ochre crossing and a distant pale run visible even at thumbnail size
- **AND** the worker and pump-room background are absent

#### Scenario: Render the wider portrait

- **WHEN** an artist selects the Portrait camera in either scene
- **THEN** Lain is recognizable by the shape of her eye, her uneven chestnut fringe and the crossed ribbon at her left temple
- **AND** her thumbs and index fingers bound all four sides of a rectangle around her left eye, with the fingertips meeting in the camera view and the other fingers curled toward the palms

#### Scenario: Compare the engraving

- **WHEN** the artist selects `Series of Tubes | Engraving` in the same file and renders its camera
- **THEN** the engraved version presents the same close-up with ink lines and a limited palette
- **AND** the round iris, square wounded pupil, and layered pipes remain visible in that treatment
- **AND** both scenes use the same editable hand meshes

#### Scenario: Compare pipe studies

- **WHEN** an artist switches among scenes 01 through 04
- **THEN** the hands, face, eye and camera framing match the realistic portrait
- **AND** the first three studies show a receding pipe network, a ruptured main and backlit pipes inside the square wound
- **AND** the fourth study shows pipes crossing the wound margin and entering the surrounding iris
- **AND** the original realistic and engraved scenes remain available

#### Scenario: Inspect the integrated eye

- **WHEN** an artist selects Vascular Iris and renders the active camera
- **THEN** Vascular Iris shows the blood vessels merging into pipe runs that form the iris from the outer rim to the wounded square pupil
- **AND** selecting Ciliary Folds shows the iris formed from rows of bent pipes
- **AND** metal and tissue share a continuous corneal reflection and upper eyelid shadow
- **AND** the face, hands and framing match the original realistic portrait

#### Scenario: Open Embedded Network

- **WHEN** an artist opens the Blender file
- **THEN** the active scene is Embedded Network and the Solid camera view exposes the iris and pipework
- **AND** the rendered view shows stepped teal, ivory and ochre pipes under a common corneal reflection around a dark, torn square pupil
- **AND** the main pipe crossings are separated in depth and the lower runs recede under iris fibres
- **AND** fine vessels branch near the eye corners and fade into the whites before reaching the iris
- **AND** the portrait and cameras are shared with the other color studies

### Requirement: Frame the Sunrise illustration behind glass

Media SHALL provide an editable Blender scene built from the local city
illustration with a high-rise apartment window between the camera and the artwork.

#### Scenario: Reopen the saved scene

- **WHEN** an artist opens the generated file without the source PNG
- **THEN** the artwork is available at its original aspect ratio
- **AND** the artist can adjust the glass and the artwork independently

#### Scenario: Render the window

- **WHEN** the artist renders the rear view after the opening reflection
- **THEN** tall glazing fills the frame behind Bob, with no books on display
- **AND** the figure and room share the illustration’s cool palette and graphic shading
- **AND** the shot includes his head, clasped hands and upper legs

#### Scenario: View the observer

- **WHEN** the artist renders the rear view
- **THEN** IBM Bob in a tailored dark suit, white shirt, tie and blue hard hat stands on the floor facing the window with both hands together behind his back
- **AND** the figure on the bridge remains visible

#### Scenario: Play the window animation

- **WHEN** an artist plays the saved scene
- **THEN** the observer repeatedly draws back, strikes the glass with his hard hat and recoils
- **AND** his hands separate in the rear view
- **AND** a close view shows him pinch a crooked knot, straighten it, keep his left arm down and withdraw his right hand without passing through the fabric
- **AND** the close view shows Bob’s white casing, round black eyes and fixed smile as his head turns
- **AND** the contact poses, approaches and recoveries vary while the feet stay planted
- **AND** the impacts follow the music cue and remain editable without the reference clip

#### Scenario: Follow the last impact

- **WHEN** the artist plays through the final bar
- **THEN** the final strike breaks through the pane and his head remains lodged as his body goes slack
- **AND** one exterior shot shows the impact and staggered release of his shoulders and hands, then holds still
- **AND** blood, clots and drops build up around the impact and spray onto his suit
- **AND** the stain at each contact spreads across the glass over several frames
- **AND** the drips, smears and old cracks clear the opening when the pane breaks
- **AND** recorded impacts lead the quieter glass resonance and the last hit adds a shatter, with music and effects on separate tracks

#### Scenario: Retrieve the production files

- **WHEN** an editor builds the Sunrise assets from `another_week_in_the_prompt_factory/2026_w52` with repository bucket access
- **THEN** Bazel verifies the city image, music cut, editable scene and playback copy against their pinned digests
- **AND** an editor can build any one of the files independently
- **AND** the movie preserves the scene's native 1920 × 1080 framing, materials and geometry

#### Scenario: Publish media assets

- **WHEN** an editor uploads an asset through `//projects/media:upload`
- **THEN** the media writer preserves the production directory supplied in the relative path
- **AND** existing productions keep their pinned object keys

### Requirement: Reimu reference fidelity

One exact candidate SHALL match the canonical Reimu Fumo variant in every
fixed view defined by review contract
`sha256:4835f1595995db408567044849ff8f2f19717b9ce1a6492fc85de34755ac7be4`,
with no major identity or silhouette defect. Evidence SHALL be a
self-contained candidate packet inspected against the exact contract bytes,
with the candidate and packet digests recorded. This preserves legacy
`criterion-001`, revision 3, required by criteria revision 4.

#### Scenario: Review the exact variant in every fixed view

- **WHEN** a candidate is proposed for acceptance
- **THEN** its exact packet is compared with the controlling references in the contract's front, rear, side, three-quarter, and mirrored three-quarter views
- **AND** the recorded candidate and packet digests identify the inspected bytes
- **AND** any major identity or silhouette defect prevents acceptance

### Requirement: Reimu measured landmarks

Calibrated comparisons SHALL put every critical canonical-view landmark
within `0.03 Wh`, silhouette extrema and major gaps within `0.05 Wh`, and
uncertain depth landmarks inside the frozen bands bound by review contract
`sha256:4835f1595995db408567044849ff8f2f19717b9ce1a6492fc85de34755ac7be4`.
Aligned measurements SHALL be published and tied to the exact candidate,
contract, landmark file, references, cameras, and render digests. This
preserves legacy `criterion-002`, revision 3, required by criteria revision 4.

#### Scenario: Validate calibrated measurements and uncertainty bands

- **WHEN** the exact candidate's landmark evidence is evaluated
- **THEN** calibration and annotated endpoints follow the frozen contract and landmark file, with camera calibration within `0.02 Wh` for a valid comparison
- **AND** all critical landmarks meet `0.03 Wh`, silhouette extrema and major gaps meet `0.05 Wh`, and uncertain depths stay inside the frozen bands, including stuffed-head depth `0.66-0.82 Wh` and outer-hair depth `0.71-0.87 Wh`
- **AND** the aligned measurements identify the candidate, contract, landmark file, references, cameras, and renders by digest
- **AND** a failed calibration invalidates the comparison instead of being scored as a model failure

### Requirement: Reimu plush construction

The neutral model SHALL read as sewn and softly stuffed, with plausible panel
thickness, seams, gathers, compression, attachment, and contact and no
helmet, card, armor, hollow-tube, cone, floating, clipping, or
disconnected-primitive failure. Review SHALL inspect the exact fixed-view
and presentation renders in the immutable candidate packet. This preserves
legacy `criterion-003`, revision 2, required by criteria revision 4.

#### Scenario: Reject visible construction failures

- **WHEN** the neutral candidate's fixed-view and presentation renders are inspected
- **THEN** its parts show plausible sewn and softly stuffed construction, attachment, and contact
- **AND** none of the listed construction failures is present
- **AND** visible floating, clipping, disconnected construction, or accidental tangency above `0.02 Wh` is a major failure regardless of averages, as specified by the frozen landmark contract

### Requirement: Reimu independent visual review

Two implementation-blind reviewers identified by stable ID and role SHALL
recognize the exact variant, score every applicable visual category at least
`8/10`, and report no major visible failure on the same candidate and
review-contract digests. Both independent category matrices and reviewer
identities SHALL be published in the immutable candidate packet. This
preserves legacy `criterion-004`, revision 2, required by criteria revision 4.

#### Scenario: Obtain two complete reviews of the same candidate

- **WHEN** final visual acceptance is proposed
- **THEN** two implementation-blind reviewers with recorded stable IDs and roles each recognize the exact canonical variant
- **AND** each review scores every applicable visual category at least `8/10` and reports no major visible failure
- **AND** both category matrices and identities are in the immutable packet and refer to the same candidate and review-contract digests

### Requirement: Reimu reusable structure

The deliverable SHALL contain one clearly named reusable collection with
intentional meshes, materials, armature, actions, controls, transforms, and
no review-only content or missing dependency. Verification SHALL append only
the reusable collection into a blank file, clean-reopen it, and publish the
structure and dependency audit. This preserves legacy `criterion-005`,
revision 2, required by criteria revision 4.

#### Scenario: Use the collection in a clean file

- **WHEN** only the reusable collection is appended into a blank Blender file and that file is clean-reopened
- **THEN** its intentional meshes, materials, armature, actions, controls, and transforms are present and usable
- **AND** no review-only content or missing dependency is found
- **AND** the structure and dependency audit is published for the exact candidate

### Requirement: Reimu animation readiness

The same candidate SHALL deform without visible tearing or clipping in
seated neutral, actual head-yaw turn, arm-wave, and combined validation
actions. Verification SHALL exercise the stored actions and publish
fixed-view pose renders tied to the exact candidate digest. This preserves
legacy `criterion-006`, revision 2, required by criteria revision 4.

#### Scenario: Exercise every validation action

- **WHEN** the exact candidate's stored seated-neutral, actual head-yaw-turn, arm-wave, and combined validation actions are exercised
- **THEN** no action shows visible tearing or clipping
- **AND** the published fixed-view pose renders identify the same candidate digest used for the other acceptance checks

### Requirement: Reimu technical integrity

The same candidate SHALL have no unintended non-manifold boundary,
degenerate geometry, duplicate object name, broken modifier, dependency
cycle, local path disclosure, or unpacked required resource. Verification
SHALL run the pinned-Blender clean-open audit against the exact candidate
and publish its machine-readable result. This preserves legacy
`criterion-007`, revision 2, required by criteria revision 4.

#### Scenario: Audit the clean-opened candidate

- **WHEN** pinned Blender clean-opens and audits the exact candidate
- **THEN** no unintended non-manifold boundary, degenerate geometry, duplicate object name, broken modifier, dependency cycle, local path disclosure, or unpacked required resource is found
- **AND** the machine-readable audit result is published for those exact bytes

### Requirement: Reimu exact-byte delivery

A self-contained packet SHALL prove pinned-Blender rendering from the exact
pinned repository bucket object, preserve the exact controlling reference identities
with the repository fan-work notice, and ensure
`//projects/media/reimu_fumo:reimu_fumo` exposes only the accepted reusable asset.
Verification SHALL hydrate and rerender the pinned bucket object, compare
packet and object digests, verify the fan-work notice and reference
identities, and inspect the final Bazel target. This preserves legacy
`criterion-008`, revision 3, required by criteria revision 4.

#### Scenario: Verify the pinned asset before exposing it

- **WHEN** the reusable asset is prepared for final delivery
- **THEN** the exact pinned repository bucket object is hydrated and rerendered with pinned Blender and its object and packet digests are compared
- **AND** the self-contained packet preserves the exact controlling reference identities and repository fan-work notice
- **AND** `//projects/media/reimu_fumo:reimu_fumo` exposes only the asset that passed every required criterion on those exact bytes
- **AND** a donor, rejected candidate, or successful capability coupon is not exposed as the accepted reusable asset

### Requirement: Preserve the blocked Reimu continuation

The migrated change MUST preserve the open outcome, blocked execution, and
absence of an accepted candidate or result recorded at migration. It MUST
remain open with no accepted candidate or result until all required model
criteria pass. Autonomous modeling MUST NOT resume unless a sponsor-approved
skilled Blender artist
or a genuinely different organic authoring capability, independently proven
outside the failed broad-transform and fixed-dose families, is available.
The migration itself MUST NOT be treated as authorization to resume modeling
or capability experiments. The eight acceptance requirements above preserve
[criteria revision 4][criteria]; this continuation
constraint preserves the [terminal result][flatten-dose-response-018-result]
and does not replace an acceptance criterion.

#### Scenario: Migrate the terminal failed capability investigation

- **WHEN** the legacy goal and attempt `flatten-dose-response-018` are migrated to OpenSpec
- **THEN** the outcome remains open, execution remains blocked, and every required model acceptance task stays unchecked
- **AND** the failed 32.44312678772848 percent reduction at 27 strokes is preserved against the unchanged 35 percent gate, with root and tip tests recorded as withheld
- **AND** accepted transport or capability evidence does not imply that any Reimu model criterion passed

#### Scenario: Evaluate a proposed resumption

- **WHEN** a future executor considers continuing the unfinished asset
- **THEN** the executor first establishes the recorded artist or different-capability unblock condition and the authority to execute
- **AND** generic desktop input transport, more Flatten dose, parameter tuning, or repetition of the rejected families does not satisfy that condition

### Requirement: Continue the process contract without the removed goal tool

The authoritative [process contract](../../../reimu_fumo/assets/PROCESS.md) SHALL
remain executable after the legacy goal tool was removed. Its attempt, plan,
checkpoint, blocker, and closure state SHALL be recorded in the owning OpenSpec change
and its durable evidence, not in a goal store. The contract SHALL NOT require a
removed goal command, goal store, or goal record format for any required stage
gate.

#### Scenario: Execute a stage gate after the goal tool removal

- **WHEN** an authorized coordinator executes a required Reimu stage gate
- **THEN** the attempt, plan, checkpoint, blocker, and closure state are recorded in the owning change and its evidence
- **AND** no removed goal tool, goal store, or goal record format is required to satisfy the gate

[criteria]: https://forgejo.alwaldend.com/alwaldend/src/src/commit/4977e807867f7f9fec3d437402f4551c94eb7a67/projects/renders/openspec/changes/reimu-fumo-finish/provenance/source/criteria.yaml
[flatten-dose-response-018-result]: https://forgejo.alwaldend.com/alwaldend/src/src/commit/4977e807867f7f9fec3d437402f4551c94eb7a67/projects/renders/openspec/changes/reimu-fumo-finish/provenance/source/attempts/flatten-dose-response-018/result.md

### Requirement: Editable Sisyphus stage

Week 53 SHALL provide a self-contained Blender scene in which Reimu
pushes a boulder up a glacier. The reusable plush SHALL remain available
independently. The city and synthwave studies SHALL remain playable
without a character.

#### Scenario: Play the glacier loop

- **WHEN** an artist opens _Highpass · Circuit_ with automatic script execution disabled
- **THEN** the silent 24-second shot plays at 60 fps with Reimu visibly pushing the boulder uphill
- **AND** Reimu takes 64 alternating steps, planting each boot on the snow while lifting the other
- **AND** the boots and boulder travel uphill over stationary snow as the camera follows
- **AND** the boulder completes three turns at varying speed and the next pose matches the opening

#### Scenario: Open and render the uphill roll

- **WHEN** an artist opens Afterglow or Eventide on its own
- **THEN** the segmented marble sphere rolls uphill and back on the same gentle, narrow, white marble incline in both scenes
- **AND** the landscape framing shows the setting above and below the causeway and leaves room downhill for a character, without overlays or external assets

#### Scenario: Retrieve the weekly scenes

- **WHEN** an editor builds the assets for `another_week_in_the_prompt_factory/2026_w53` with repository bucket access
- **THEN** Circuit, Afterglow and Eventide each have an editable scene
- **AND** the reusable plush stays in `reimu_fumo` and is not required to build the episode
- **AND** the same asset set includes the complete supplied Opus recording of _Rite Of Ascendancy_

#### Scenario: Build the episode locally

- **WHEN** an editor renders the HyperFrames composition from the Blender frames
- **THEN** the 24-second cycle supplies frame 1092 for the still and 24 repeats for the full film
- **AND** the film preserves the entire recording at its original tempo
- **AND** the build needs no uploaded copy of the still or videos
