## MODIFIED Requirements

### Requirement: Separate application installation

Terraform SHALL own rental creation and exposure. The image SHALL use the configured workspace.
The versioned worker SHALL include the runtime, node sources, locked packages,
profile catalog, workflow files and auxiliary assets. It SHALL download only
the selected weights, enable only the selected nodes and preserve user edits
on restart. No remote application installation SHALL be required.
Traefik SHALL verify Basic credentials for HTTPS and WebSocket requests and
strip the Authorization header. The provider launch command SHALL omit the web login and TLS key.

#### Scenario: Start a fresh worker

- **WHEN** a rental starts with a registered profile
- **THEN** the worker SHALL serve authenticated HTTPS only after the selected nodes load
- **AND** missing required assets or credentials SHALL prevent readiness

#### Scenario: Update a retained installation

- **WHEN** an operator wants to switch the worker release or profile
- **THEN** Terraform SHALL surface replacement in the rental plan so files can be exported first

#### Scenario: Secure the rental endpoint

- **WHEN** the rental has an assigned public IP and mapped SSH port
- **THEN** the controller SHALL deliver a Vault-issued Alwaldend IP certificate and bcrypt login over verified SSH
- **AND** clients SHALL verify the endpoint using the Alwaldend server issuer
