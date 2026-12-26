# Agent usage report Specification

## Purpose

Measure agent and approval workload locally while keeping private session contents out of the report.

## Requirements

### Requirement: Count recorded model requests once

The offline report SHALL read explicitly selected rollouts, group usage by role
and separate cached input, uncached input and output without exposing trace contents.

#### Scenario: History appears more than once

- **WHEN** a caller supplies repeated responses, inherited history and cumulative snapshots
- **THEN** each locally recorded model response contributes once and cumulative totals do not add usage

#### Scenario: Missing usage

- **WHEN** a selected thread has no request usage records
- **THEN** the report identifies the coverage gap in aggregate

### Requirement: Measure review repetition without reusing decisions

The report SHALL identify rapid identical requests across approval contexts for
the same parent turn without outputting action contents or granting permission.

#### Scenario: A second review reaches a different verdict

- **WHEN** an identical action is reviewed in two contexts for the same parent turn within one minute
- **THEN** both reviews contribute their own usage and the repetition is counted independently of their verdicts
