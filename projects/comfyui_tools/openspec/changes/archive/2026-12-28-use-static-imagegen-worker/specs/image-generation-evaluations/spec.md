## MODIFIED Requirements

### Requirement: Explicit retained-run reuse

The run command SHALL accept an explicit previous retained-run directory only
with cleanup disabled. It SHALL match selected hardware/model installations,
provider endpoint and namespace, validate distinct retained instance identities
and exact live ownership, and compare nonempty fingerprints of the compiled
provisioning inputs before accepting reuse. It SHALL reject missing, stopped or incompatible instances
without allocating replacements or deleting rentals. New prompts, cases,
workflows and sampling settings SHALL receive independent result directories
with provenance back to the retained rental. Active work SHALL retain bounded
deadlines and ownership monitoring; retention SHALL NOT imply a spending timer.

#### Scenario: A second artistic iteration

- **WHEN** a retained installation matches the selected model and hardware and the operator supplies revised cases or sampling
- **THEN** the new run SHALL execute on the same instance without searching offers, allocating, reinstalling or overwriting prior results

#### Scenario: Incompatible or lost retained installation

- **WHEN** the prior journal names a foreign, duplicated, released, absent, stopped or differently provisioned instance
- **THEN** the command SHALL fail before workload execution and SHALL leave account resources unchanged

#### Scenario: Changed installed source or requirements

- **WHEN** the worker release, selected first-party node contents, requirements, effective runtime or startup template differ from the prior installation, or the prior journal lacks its fingerprint
- **THEN** reuse SHALL fail before execution without changing account resources, while identical contents at another local path and unused model-specific source changes SHALL remain compatible

### Requirement: Profile-selected evaluation modules

The evaluator SHALL select a versioned worker and pass the model profile and a bcrypt login for Traefik at startup. The image SHALL enable only the selected modules. The reuse fingerprint SHALL cover the release and selected profile inputs without including credentials.

#### Scenario: Model profiles select different modules

- **WHEN** a Juggernaut evaluation and a NoobAI evaluation are prepared
- **THEN** both installations SHALL include Prompt Sequence, and only the NoobAI installation SHALL include Image Sequence
