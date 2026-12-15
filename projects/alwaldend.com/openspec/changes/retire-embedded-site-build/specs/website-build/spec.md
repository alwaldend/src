## Purpose

Build and publish site content separately from the hosting runtime.

## ADDED Requirements

### Requirement: Independent content build

The website SHALL build its Hugo content without a Go guest, an OPS
profile or an embedded site image.

#### Scenario: Build site and plan the website VMs

- **WHEN** the website is rendered and its infrastructure is planned
- **THEN** the Hugo archive is available without the former server package
- **AND** both guests retain their addresses and persistent disks
- **AND** the production origin record keeps its existing name
