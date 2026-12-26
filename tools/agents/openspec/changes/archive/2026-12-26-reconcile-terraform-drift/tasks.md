## 1. Update Terraform deployment guidance

- [x] 1.1 Document full-plan review, drift reconciliation, and necessary partial applies in the infrastructure skill.
- [x] 1.2 Add evaluation cases for unexpected drift and prerequisite recovery.
- [x] 1.3 Cover unrelated additions in a shared plan and require an explicit decision for each group of changes.

## Archive review

Terraform guidance requires full-plan reconciliation, including a return to
the full plan after authorized partial changes.
