# blender-image Specification

## Purpose

The headless Blender image includes the repository build so rendering can
start without installing software at launch.

## Requirements

### Requirement: Headless Blender image

The image SHALL run the repository Blender build without installing software at startup.

#### Scenario: Offline render

- **WHEN** an operator renders the factory scene without network access
- **THEN** Blender writes a PNG frame without a display server

#### Scenario: Shared package lock

- **WHEN** another image adds a package to the shared Ubuntu lock
- **THEN** Blender keeps its existing runtime layer unless a selected package changes

#### Scenario: Docker Hub publication

- **WHEN** Images publishes the Ubuntu and Blender layouts
- **THEN** the versioned Docker Hub tags resolve to the Linux AMD64 layout digests

#### Scenario: Multiple registry tags

- **WHEN** a local layout lists tags for Docker Hub and Forgejo
- **THEN** each publisher copies and verifies only its own tags using the same layout digest

#### Scenario: Rebuild without retagging

- **WHEN** rebuilding the image changes its digest without changing its tags
- **THEN** both publishers select the new digest from the built layout without a source inventory update
