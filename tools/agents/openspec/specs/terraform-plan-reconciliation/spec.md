# terraform-plan-reconciliation Specification

## Purpose

Operators review all changes in an authorized Terraform root and resolve
unexpected or out-of-scope actions before applying the plan.

## Requirements

### Requirement: Reconcile the full Terraform plan

The infrastructure skill SHALL direct operators to review and apply the full plan for each authorized Terraform root and explicitly resolve unexpected, broken, or unauthorized actions.

#### Scenario: An unexpected action appears in the plan

- **WHEN** a full plan shows a change that is broken, unexpected, or out of scope
- **THEN** the operator SHALL diagnose and record its disposition and generate a fresh full plan after reconciliation

#### Scenario: A partial apply is necessary

- **WHEN** a necessary prerequisite or recovery step cannot be performed through the current full plan
- **THEN** the operator SHALL document the reason and excluded changes, apply only the reviewed authorized subset, and return to the full plan
