# repository-inventory Specification

## Purpose

Repository inventories draw on owner metadata and shared module boundaries,
while dependency checks enforce artifact isolation.

See [`tools/repo_quality/README.md`](../../../../../tools/repo_quality/README.md).

## Requirements

### Requirement: Derived repository inventories

The project inventory SHALL derive descriptions from project READMEs. Each
owner SHALL declare its own OpenSpec validation suite alongside the workspace
configuration.

#### Scenario: An owner updates a project description

- **WHEN** a project README changes its description
- **THEN** the inventory freshness check detects a stale index until regeneration

#### Scenario: Add an OpenSpec owner

- **WHEN** Gazelle processes an owner's OpenSpec configuration
- **THEN** it generates the local workspace source and validation targets

### Requirement: Complementary artifact boundary checks

Repository validation SHALL provide explicit artifact-dependency checks that reject forbidden indirect dependencies independently of package exceptions and exclude execution-tool edges. Its documentation SHALL state the audited roots and graph limitations.

#### Scenario: A runtime target consumes a forbidden artifact indirectly

- **WHEN** an audited target reaches a tools, infrastructure or user artifact through ordinary dependencies
- **THEN** its dependency-boundary check fails

#### Scenario: A build uses an execution tool

- **WHEN** an audited target uses a declared execution tool
- **THEN** that edge is excluded from artifact-dependency enforcement
