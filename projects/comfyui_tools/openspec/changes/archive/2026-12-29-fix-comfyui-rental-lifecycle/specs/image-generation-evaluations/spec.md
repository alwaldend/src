## ADDED Requirements

### Requirement: Rental authentication lifetime

The evaluator SHALL check fresh issuance access before paying for each rental and use a fresh session to request its certificate. It SHALL generate temporary web credentials for client requests and deliver only the password verifier to the installer.

#### Scenario: Queued rental

- **WHEN** the next rental starts after the first token expires
- **THEN** it can obtain a certificate without the initial session or a personal login

#### Scenario: Lost issuance access

- **WHEN** the controller cannot confirm permission to issue a certificate
- **THEN** it skips the paid create request and reports the failure
