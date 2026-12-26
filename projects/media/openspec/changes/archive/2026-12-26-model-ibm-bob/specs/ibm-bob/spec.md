## Purpose

Provide a standalone IBM Bob model for editing and rendering.

## ADDED Requirements

### Requirement: Editable character

The scene SHALL contain a newly modeled character with a blue hard hat, white casing, dark eyes and smile, tailored black suit, shirt, tie, hands and shoes.

#### Scenario: Open the asset on a different workstation

- **WHEN** an artist opens the scene with automatic execution disabled
- **THEN** the character and studio are present without any linked film, external texture or script dependency

#### Scenario: Render a portrait

- **WHEN** the artist renders the portrait camera in Cycles
- **THEN** the hard hat, face, collar and lapels are visible together
- **AND** the face and helmet are clean and dry

### Requirement: Animation controls

The character SHALL have a poseable body, separate finger joints, a movable helmet and foot controls that drive the legs.

#### Scenario: Pose the character

- **WHEN** an artist turns the head, bends an elbow, curls a finger and raises a foot
- **THEN** the face, hat, sleeve, fingertip and corresponding shoe follow their controls
- **AND** the opposite shoe stays planted as the pelvis lowers
- **AND** clearing the transforms restores the starting pose
