## Why

The private launcher attribute forces consumers to build the bundled Go runner for every invocation.

## What Changes

Accept a caller-supplied executable for the generated invocation and retain the bundled launcher by default.

## Capabilities

### Modified Capabilities

- `terraform-execution` covers Terraform launcher selection.

## Impact

Terraform rules and command maps retain the existing CLI, provider files and invocation format.
