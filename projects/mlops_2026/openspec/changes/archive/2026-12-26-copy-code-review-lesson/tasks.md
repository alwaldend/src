## 1. Implementation

- [x] 1.1 Rebase the task-owned branch onto current master.
- [x] 1.2 Apply reviewed fixes and replace local CSV/requirements with pinned Bazel inputs.
- [x] 1.3 Add the executable, declared model/metrics outputs, E2E test, and documentation.

## 2. Verification and delivery

- [x] 2.1 Verify sample reproducibility and reloadable artifacts; build the full-data model.
- [x] 2.2 Pass OpenSpec validation, repository quality, and affected semantic lint.
- [x] 2.3 Review the aggregate diff and prepare PR 148 delivery; publication state is owned by the delivery receipts.

## Archive review

Module 2 contains the copied training lesson. The training target and data
tests cover its pinned inputs and reproducibility.
