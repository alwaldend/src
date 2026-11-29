# project-dns Specification

## Purpose

Record the retirement of this project's landing DNS infrastructure while
preserving its repository documentation and builds.

## Requirements

### Requirement: Keep landing infrastructure retired

The project SHALL have no dedicated landing DNS declaration, Terraform root, or
operational source export. The main site SHALL publish its canonical landing
at `/projects/media/` and redirect `/projects/renders/` to that page.

#### Scenario: Inspect the project after landing retirement

- **WHEN** the project tree is consumed
- **THEN** it contains no landing DNS declaration, Terraform DNS stage, or
  landing build target, and the main site owns its landing page

#### Scenario: Navigate to the media landing

- **WHEN** a visitor opens `/projects/media/`
- **THEN** the main site serves the Media landing page

#### Scenario: Follow the former landing URL

- **WHEN** a visitor opens `/projects/renders/`
- **THEN** the main site redirects to `/projects/media/`
