## ADDED Requirements

### Requirement: Packaged Galaxy metadata

The source collection SHALL include its declared README and filter plugins.
Each exact dependency version in Galaxy metadata SHALL match the version
available from the packaged Galaxy lock repository.

#### Scenario: Discover the packaged collection

- **WHEN** Ansible lists the combined collections tree
- **THEN** it finds `alwaldend.main` and every declared dependency at the advertised version

#### Scenario: Read a source collection

- **WHEN** a consumer opens the source mapping under `alwaldend/main`
- **THEN** the declared README and the Traefik filter are available alongside the role and playbook sources
