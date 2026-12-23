# ffmpeg-conversion Specification

## Purpose

Convert a declared media file into a build output that another target can use directly.

## Requirements

### Requirement: Convert media in the build sandbox

The conversion rule SHALL run the local FFmpeg command in the sandbox with a declared input and output and preserve the specified order of input and output options.

#### Scenario: Render a generated frame sheet

- **WHEN** a composition references a frame sheet produced by a conversion target under its asset directory
- **THEN** the rendered video includes the converted frames at the requested relative path
- **AND** the source directory remains unchanged

#### Scenario: Conversion failure

- **WHEN** FFmpeg rejects an input or option
- **THEN** the build fails before a consumer can render the failed conversion
