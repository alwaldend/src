## MODIFIED Requirements

### Requirement: Rental planning and port discovery

Terraform SHALL select a validated offer when planning a new or replacement rental, apply only that offer ID, and retain the recorded ID for an existing contract. The provider SHALL wait for all requested port mappings within the existing deadline.

#### Scenario: Marketplace changes after planning

- **WHEN** another eligible offer ranks first after the plan is displayed
- **THEN** apply uses the reviewed ID without repeating the search

#### Scenario: Retained contract

- **WHEN** an instance is already running and only dependent certificate inputs change
- **THEN** the plan preserves the contract even if the marketplace returns no offers
