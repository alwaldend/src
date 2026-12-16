## ADDED Requirements

### Requirement: Scope expert tuning to the selected model

The role SHALL apply the requested thread and cache settings only to the matching repository.

#### Scenario: Settings change

- **WHEN** an operator tunes an existing CPU expert launch twice
- **THEN** the launch contains one copy of the latest settings and unchanged settings need no restart

#### Scenario: Other models

- **WHEN** the active model does not match the tuning profile
- **THEN** the role leaves expert and thread settings unchanged

#### Scenario: Existing tuned service

- **WHEN** the current launch already sets thread count and cache size
- **THEN** the role replaces the managed options and sets the configured physical batch size once

#### Scenario: Reasoning preference

- **WHEN** a matching profile specifies a reasoning mode
- **THEN** the role sets the model's default reasoning mode without changing other models

#### Scenario: Disable the host prompt cache

- **WHEN** the matching profile sets the RAM prompt cache limit to zero
- **THEN** the launch disables the RAM prompt cache exactly once and preserves the configured GPU expert cache

#### Scenario: Recover a missing GPU expert cache

- **WHEN** an operator explicitly requests a reload for a matching expert profile
- **THEN** the role restarts and verifies the service even if the arguments have not changed
