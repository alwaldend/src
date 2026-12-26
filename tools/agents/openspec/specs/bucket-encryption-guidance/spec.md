# bucket-encryption-guidance Specification

## Purpose

Make encryption at rest the default for buckets across infrastructure projects.

## Requirements

### Requirement: Encrypt buckets by default

The infrastructure skill SHALL require encryption at rest for every bucket
unless the project documents a specific reason for an exception.

#### Scenario: Short-lived private staging

- **WHEN** a private staging bucket expires uploads after one day
- **THEN** the guidance still calls for encryption at rest

#### Scenario: Incompatible consumer

- **WHEN** a workload needs an exception
- **THEN** the guidance requires documenting the reason with the bucket
