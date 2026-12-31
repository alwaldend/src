## ADDED Requirements

### Requirement: Desktop setup without biometric sensors

The sensorless desktop SHALL offer Android's screen-lock picker after
Location services and allow the interactive administrator to finish setup.

#### Scenario: Advance past Location

- **WHEN** the user chooses Next on Location services
- **THEN** Android shows the credential picker without requesting biometric enrollment

#### Scenario: Choose whether to set a lock

- **WHEN** the user confirms the option to skip setting a lock
- **THEN** setup advances to the next page
- **AND** backing out of the picker without confirming returns to Location services

#### Scenario: Finish setup

- **WHEN** the first desktop administrator completes setup with a headless system user
- **THEN** both device provisioning and setup for the interactive user are complete

#### Scenario: Launcher on the software display

- **WHEN** the administrator finishes setup on a software canvas
- **THEN** SystemUI draws the underlying content without using the hardware ripple shader
- **AND** the launcher remains visible
