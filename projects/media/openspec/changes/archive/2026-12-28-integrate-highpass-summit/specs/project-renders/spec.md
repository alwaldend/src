## MODIFIED Requirements

### Requirement: Editable Sisyphus stage

Week 53 SHALL provide a self-contained Blender scene in which Reimu
pushes a boulder up a glacier. The reusable plush SHALL remain available
independently. The city and synthwave studies SHALL remain playable
without a character.

#### Scenario: Play the glacier loop

- **WHEN** an artist opens _Highpass · Summit_ with automatic script execution disabled
- **THEN** the silent 24-second shot plays at 60 fps with Reimu visibly pushing the boulder uphill
- **AND** the boulder completes 24 turns at varying speed and the next pose matches the opening

#### Scenario: Open and render the uphill roll

- **WHEN** an artist opens Afterglow or Eventide on its own
- **THEN** the segmented marble sphere rolls uphill and back on the same gentle, narrow, white marble incline in both scenes
- **AND** the landscape framing shows the setting above and below the causeway and leaves room downhill for a character, without overlays or external assets

#### Scenario: Retrieve the weekly scenes

- **WHEN** an editor builds the assets for `another_week_in_the_prompt_factory/2026_w53` with repository bucket access
- **THEN** Summit, Afterglow and Eventide each have an editable scene and a still image
- **AND** the reusable plush stays in `reimu_fumo` and is not required to build the episode
- **AND** the same asset set includes the complete supplied Opus recording of _Rite Of Ascendancy_
