# resource-caps Specification

## Purpose

The infrastructure skill guides agents to set supported resource limits by
default and flag missing limits during review.

## Requirements

### Requirement: Cap resource use by default

The infrastructure skill SHALL instruct agents to set supported resource
caps by default and review missing limits.

#### Scenario: A limit is available

- **WHEN** a resource supports a cap and has no justified exception
- **THEN** the agent selects a workload-appropriate limit and verifies its units

#### Scenario: An exception is justified

- **WHEN** a specific operational reason warrants leaving a resource uncapped
- **THEN** the agent documents the reason alongside that resource's definition
