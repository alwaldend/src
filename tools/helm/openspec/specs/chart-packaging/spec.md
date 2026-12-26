# Chart packaging

## Purpose

Provide deterministic Helm archives that resolve local chart dependencies offline.

## Requirements

### Requirement: Chart package identity

The first-party chart packaging macro SHALL expose its own archive as its
single default output and identify that archive to downstream charts.
Source and dependency collections SHALL NOT report a dependency as their
own archive.

#### Scenario: Package a library consumer

- **WHEN** a chart depends on a packaged library
- **THEN** the consumer archive contains the library under `charts/` within its named root
- **AND** other charts depending on the consumer receive its own archive

#### Scenario: Collect dependencies without packaging

- **WHEN** a chart target collects packages without an archive of its own
- **THEN** the packages are available for inclusion under `charts/` and the target has no package identity
