# rsync-binary Specification

## Purpose

Allow Bazel targets to run the host rsync client with AL configuration.

## Requirements

### Requirement: Runnable rsync client

The rsync Bazel wrapper SHALL accept AL configuration and append invocation
arguments to the fixed client arguments.

#### Scenario: Call the configured client

- **WHEN** a caller runs the rsync wrapper with arguments
- **THEN** AL runs the host `rsync` client with the configured environment and the complete argument list
