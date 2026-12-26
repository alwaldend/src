# hyperframes-render Specification

## Purpose

Build a video from a declared HyperFrames composition while preserving its source directory.

## Requirements

### Requirement: Render a declared composition in isolation

The render action SHALL give HyperFrames a writable copy of the declared inputs in a Bazel sandbox and publish only the declared video output.

#### Scenario: Render with relative assets

- **WHEN** a composition references a declared asset in a subdirectory
- **THEN** the rendered video includes that asset and follows the requested frame rate
- **AND** the source directory has no new files or changes

#### Scenario: Renderer failure

- **WHEN** the renderer exits with an error
- **THEN** the action fails without publishing a video or leaving state beside the source
