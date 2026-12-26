# vastai-instance-imagegen Specification

## Purpose

Select bounded GPU offers and provide SSH access for native image-generation runtimes.

## Requirements

### Requirement: Select a template and a bounded datacenter offer

The module SHALL accept an explicit image and an optional reviewed template.
It SHALL request a verified datacenter offer with one GPU, at least 32 GiB
VRAM, at least 99% reported reliability and direct SSH connectivity. Storage
SHALL default to 100 GB and the hourly ceiling to USD 1. GPU memory above
the minimum, disk allocation, hourly ceiling and GPU model SHALL be
configurable. An explicit offer ID SHALL retain these filters. The module
SHALL create one instance only on apply. Changes in marketplace results
SHALL NOT replace an existing rental.

#### Scenario: Caller composes the module

- **WHEN** a caller supplies a reviewed template and a matching offer is available
- **THEN** the module declares one instance using the caller's image and the reviewed template settings

### Requirement: Forward native services over SSH

The module SHALL default to SSH forwarding and bind Forge to loopback.
It SHALL reject template Docker options other than environment settings
even when the caller enables authenticated HTTPS.

#### Scenario: Template publishes a web port

- **WHEN** the selected template contains a port publication option
- **THEN** planning fails before rental creation

#### Scenario: SSH metadata is available

- **WHEN** the instance has been refreshed with SSH host and port
- **THEN** the output command forwards 127.0.0.1 on the local machine to the remote loopback Forge port

#### Scenario: SSH metadata is pending

- **WHEN** the API has not returned SSH host and port
- **THEN** the forwarding command is null

### Requirement: Validate without renting

The module SHALL provide offline validation without live credentials or paid
capacity, and SHALL document the remaining live acceptance checks.

#### Scenario: Offline acceptance

- **WHEN** the packaged acceptance check runs
- **THEN** it exercises the real module through Terraform against a loopback API fixture and retains a repeatable result artifact

#### Scenario: No eligible offer

- **WHEN** no offer meets the datacenter, capacity, connectivity, and hourly ceiling constraints
- **THEN** planning fails without creating a rental

### Requirement: Shared bounded transfer prices

The shared offer declaration SHALL cap incoming and outgoing transfer prices
at USD 0.04/GB each. The regular rental and ephemeral evaluator SHALL consume
that declaration while preserving their hourly-price, resource and mandatory
verified/datacenter constraints. This rate ceiling SHALL NOT be presented as
a total spending cap.

#### Scenario: Transfer price exceeds the ceiling

- **WHEN** either transfer direction costs more than USD 0.04/GB
- **THEN** the shared search predicates SHALL exclude the offer

### Requirement: Verified evaluation manifest

The shared startup template SHALL install the evaluator's public model and node manifest from the per-instance environment only after checking its SHA-256 digest. Terraform module callers SHALL continue supplying the inline manifest.

#### Scenario: Corrupt instance payload

- **WHEN** the evaluator's compressed manifest is missing, cannot be decoded, or differs from its expected digest
- **THEN** startup SHALL terminate before replacing the local manifest or starting services
