## Why

Terraform rollouts need an explicit disposition for unexpected plan actions and drift.

## What Changes

- Make the full reviewed plan for each authorized Terraform root the deployment default.
- Allow necessary partial applies with a documented reason and a return to the full plan.

## Capabilities

### New Capabilities

- `terraform-plan-reconciliation`: guidance for full applies and explicit drift resolution.

## Impact

Updates the repository infrastructure skill and its offline evaluation cases.
