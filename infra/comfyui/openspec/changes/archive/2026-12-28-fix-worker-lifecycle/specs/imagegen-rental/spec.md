## ADDED Requirements

### Requirement: Worker readiness and renewal

The worker SHALL use one backend port for startup, readiness and forwarding. Certificate delivery and renewal on a retained rental SHALL work without free GPU capacity.

#### Scenario: A paid worker needs a certificate

- **WHEN** the rental already exists and no new offer is available
- **THEN** the operator can deliver or renew TLS without a new allocation

#### Scenario: SSH stops during service

- **WHEN** the worker loses its SSH daemon unexpectedly
- **THEN** the worker SHALL report the daemon failure and exit unsuccessfully
