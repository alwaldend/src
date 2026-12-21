## ADDED Requirements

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
