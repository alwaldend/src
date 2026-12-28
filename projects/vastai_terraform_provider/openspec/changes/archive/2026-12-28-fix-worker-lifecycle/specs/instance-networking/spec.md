## ADDED Requirements

### Requirement: Rental planning and port discovery

When given an offer query the provider SHALL plan a validated offer for each new allocation and retain the recorded ID for an existing contract. It SHALL wait for all requested port mappings within the existing deadline.

#### Scenario: Retained contract

- **WHEN** an instance is already running and only dependent certificate inputs change
- **THEN** the plan makes no new offer request and preserves the contract
