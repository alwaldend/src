# scp-binary Specification

## Purpose

Allow Bazel targets to run the host SCP client with AL configuration.

## Requirements

### Requirement: Runnable SCP client

The SCP Bazel wrapper SHALL accept AL configuration and append invocation
arguments to the fixed client arguments.

#### Scenario: Call the configured client

- **WHEN** a caller runs the SCP wrapper with arguments
- **THEN** AL runs the host `scp` client with the configured environment and the complete argument list
