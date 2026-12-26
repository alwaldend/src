## ADDED Requirements

### Requirement: Render Blender scenes on Vast.ai

The Blender skill SHALL route rental operations to the Blender runbook
and explain how to verify and recover a remote Cycles render.

#### Scenario: An SSH connection drops during a render

- **WHEN** a render loses its SSH connection
- **THEN** the guidance checks the existing rental, job and verified frames before retrying work

#### Scenario: The editor changes a caption after rendering

- **WHEN** the clean sequence is available locally and only an overlay changes
- **THEN** the guidance reuses the frames locally and keeps rental release subject to authorization
