# llama-parallel-slots Specification

## Purpose

Each parallel llama.cpp request has a separate context budget on the rental
worker.

## Requirements

### Requirement: Serve two independent contexts

The llama deployment SHALL default to two parallel slots of 262144 tokens each.
Terraform SHALL multiply the requested per-slot context by the selected slot
count when setting the total context and honor profile-specific slot counts.

#### Scenario: Concurrent requests

- **WHEN** two clients submit overlapping requests to the default rental
- **THEN** both slots can process requests simultaneously with 262144 tokens each

#### Scenario: Custom context

- **WHEN** the operator supplies a positive whole number of tokens per slot
- **THEN** each slot receives that budget, including when a profile uses a single slot

#### Scenario: Invalid context

- **WHEN** the operator requests a nonpositive or fractional context size
- **THEN** Terraform rejects the configuration before provisioning
