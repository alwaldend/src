## ADDED Requirements

### Requirement: Harbor registry image mirrors

Images SHALL provide a digest-pinned publication inventory for the enabled components of the Harbor registry chart.

#### Scenario: Stage the registry images

- **WHEN** a maintainer builds the Harbor publication target
- **THEN** the inventory covers all images used by the registry chart
- **AND** the build does not publish images
