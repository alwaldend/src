# IBM Bob

## Purpose

Provide a standalone IBM Bob model for editing and rendering.

## Requirements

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
- **AND** clearing the bone transforms restores the neutral stance

### Requirement: Tailored movement

The character SHALL have a balanced neutral bind pose, leg and facial controls and clothing that follows the body through ordinary gestures.

#### Scenario: Gesture in a suit

- **WHEN** an artist swings the upper arm by 30 degrees or nods the head by 22 degrees
- **THEN** the sleeve maintains its shoulder shape and the casing clears the collar

#### Scenario: Plant both feet

- **WHEN** an artist raises the pelvis by 20 mm or lowers it by 50 mm from neutral
- **THEN** both ankles remain at their foot targets and the socks stay inside the trousers

#### Scenario: Move the character

- **WHEN** an artist translates the master control
- **THEN** the wool pattern follows the fabric

#### Scenario: Direct the performance

- **WHEN** an artist poses a blink and rolls a shoe onto its toe
- **THEN** the eyes close and the heel rises independently of the opposite foot
