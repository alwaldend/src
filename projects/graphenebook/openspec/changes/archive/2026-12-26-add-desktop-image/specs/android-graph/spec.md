## ADDED Requirements

### Requirement: Desktop product graph

GrapheneBook SHALL provide an inspectable graph of the x86-64 Cuttlefish
desktop product without executing the final image build.

#### Scenario: Check desktop partition rules

- **WHEN** a developer runs the desktop graph test
- **THEN** Ninja resolves the desktop image outputs and the vendor policy and fstab inputs
- **AND** a missing producer fails the test
