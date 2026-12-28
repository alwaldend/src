## MODIFIED Requirements

### Requirement: Profile-selected evaluation modules

The evaluator SHALL select a versioned worker and pass the model profile at startup. The image SHALL enable only the selected modules. The reuse fingerprint SHALL cover the release and selected profile inputs without including credentials.

#### Scenario: Model profiles select different modules

- **WHEN** a Juggernaut evaluation and a NoobAI evaluation are prepared
- **THEN** both installations SHALL include Prompt Sequence, and only the NoobAI installation SHALL include Image Sequence

#### Scenario: Secure the rental endpoint

- **WHEN** the rental has an assigned public IP and mapped SSH port
- **THEN** the controller SHALL deliver a Vault-issued Alwaldend IP certificate and bcrypt login over verified SSH
- **AND** clients SHALL verify the endpoint using the Alwaldend server issuer
