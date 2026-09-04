## MODIFIED Requirements

### Requirement: Editable Sisyphus stage

The production SHALL provide a separately reopenable Blender scene with
a narrow white marble incline and a segmented stone sphere that rolls
uphill and back. The city and synthwave settings SHALL use the same
gentle climb and landscape framing. Both SHALL show the environment
above and below the causeway, leaving room downhill for a character.

#### Scenario: Open and render the uphill roll

- **WHEN** an artist opens the stage on its own with automatic script execution disabled
- **THEN** the incline and stone are independently editable and the animated camera view renders without a character, text overlay or external files

#### Scenario: Retrieve the weekly scenes

- **WHEN** an editor builds the assets for `another_week_in_the_prompt_factory/2026_w53` with repository bucket access
- **THEN** Afterglow and Eventide each have an editable scene and a still image
- **AND** the reusable plush stays in `reimu_fumo` and is not required to build the episode
- **AND** the same asset set includes the complete supplied Opus recording of _Rite Of Ascendancy_
