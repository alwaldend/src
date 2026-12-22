## ADDED Requirements

### Requirement: Headless Blender image

The image SHALL run the repository Blender build without installing software at startup.

#### Scenario: Offline render

- **WHEN** an operator renders the factory scene without network access
- **THEN** Blender writes a PNG frame without a display server

#### Scenario: Shared package lock

- **WHEN** another image adds a package to the shared Ubuntu lock
- **THEN** Blender keeps its existing runtime layer unless a selected package changes
