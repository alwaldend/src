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
The Reimu asset is unfinished; these baseline requirements preserve existing
evidence and publication constraints without claiming an accepted model.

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
