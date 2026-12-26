## ADDED Requirements

### Requirement: Blender skill discovery

Repository discovery SHALL omit `blender-reference-fidelity` and retain
`repo-blender`.

#### Scenario: Supplied visual references

- **WHEN** an agent opens a Blender file to match supplied photographs
- **THEN** repository guidance selects `repo-blender` without requiring a
  separate reference fidelity skill
