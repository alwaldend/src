# bazel-resource-scheduling Specification

## Purpose

Reduce resource contention from independent Bazel builds on host-bot through conservative per-invocation scheduling defaults.

## Requirements

### Requirement: Reduced per-invocation scheduling defaults

The managed user Bazel configuration SHALL set four concurrent jobs and a local CPU scheduling budget of `HOST_CPUS*0.25` for builds and tests. These defaults SHALL NOT be described as an aggregate host-wide resource cap.

#### Scenario: Build or test reads the managed defaults

- **WHEN** a new Bazel build or test invocation loads the managed user configuration without overriding its resource settings
- **THEN** it receives `--jobs=4` and `--local_resources=cpu=HOST_CPUS*0.25`

#### Scenario: Independent workspaces build concurrently

- **WHEN** separate Bazel servers build in multiple workspaces
- **THEN** each receives its own scheduling budget, without sharing an aggregate limit

### Requirement: Dedicated runner scheduling budgets

The dedicated Forgejo runner's managed Bazel configuration SHALL derive its job
limit and CPU scheduling budget from 80% of the detected host CPUs and its memory
scheduling budget from 80% of the detected host RAM. These SHALL be per-invocation
scheduling budgets, not hard process or aggregate host-wide resource limits.
Forgejo runner capacity SHALL remain one job at a time.

#### Scenario: Runner builds or tests the checked-out revision

- **WHEN** a Bazel build or test loads the runner's managed defaults without overrides
- **THEN** the job limit and CPU budget are calculated from `HOST_CPUS*0.8`
- **AND** the memory budget is calculated from `HOST_RAM*0.8`
- **AND** Forgejo schedules at most one job on the runner

#### Scenario: Workstation uses its independent configuration

- **WHEN** a workstation build loads its managed defaults
- **THEN** the runner-specific resource budgets do not change the workstation defaults
