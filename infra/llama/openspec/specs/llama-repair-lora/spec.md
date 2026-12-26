# llama-repair-lora Specification

## Purpose

The AtomicChat Qwen4 worker verifies the matching repair adapter before
serving requests.

## Requirements

### Requirement: Apply the matching repair adapter

The worker SHALL verify the SHA-256 digest of the pinned AtomicChat Qwen4
repair adapter before enabling it at full scale.

#### Scenario: AtomicChat Qwen4 is active

- **WHEN** the worker starts the AtomicChat Qwen4 model
- **THEN** llama.cpp loads the verified adapter once at scale 1 with vision and the requested context preserved

#### Scenario: Another repository is active

- **WHEN** the rental serves a different repository
- **THEN** the worker does not install or activate the AtomicChat adapter

#### Scenario: Adapter cannot be verified

- **WHEN** the worker cannot obtain an adapter matching the configured digest
- **THEN** startup fails before llama.cpp loads the unverified adapter
