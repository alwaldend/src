# website-build Specification

## Purpose

Build and publish site content separately from the hosting runtime.

## Requirements

### Requirement: Independent content build

The website SHALL build its Hugo content without a Go guest, an OPS
profile or an embedded site image.

#### Scenario: Build site and plan the website VMs

- **WHEN** the website is rendered and its infrastructure is planned
- **THEN** the Hugo archive is available without the former server package
- **AND** the staging VM and the previous production origin retain their private addresses and ACME disks
- **AND** the origin records follow the dynamic public addresses
- **AND** the production origin record keeps its existing name
