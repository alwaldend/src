## 1. Implementation

- [x] 1.1 Add executable acceptance coverage for the CI subprocess boundary.
- [x] 1.2 Repair direct Bazel invocation and add the trunk-only workflow.
- [x] 1.3 Document checkout ownership, workspace coverage and activation.

## 2. Verification

- [x] 2.1 Validate the workflow with the pinned runner and exercise the command.
- [x] 2.2 Complete source checks, local review and prepare Forgejo delivery.

## Current behavior at archive

Forgejo CI triggers automatically on master and supports workflow_call. The
archive migration established the shared root CI entry point.
