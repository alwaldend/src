## ADDED Requirements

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
