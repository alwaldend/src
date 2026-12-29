## ADDED Requirements

### Requirement: Deferred offer search

The offer module SHALL expose its complete search query without contacting the marketplace when the caller delegates selection to the instance provider.

#### Scenario: Defer selection

- **WHEN** the caller requests only the query
- **THEN** the result includes the same filters and order as the default lookup
