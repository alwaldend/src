## 1. Acceptance contract

- [x] 1.1 Write offline Terraform lifecycle and failure fixtures before implementation; inspect fixture scenarios.

## 2. Provider implementation

- [x] 2.1 Implement bounded authenticated REST transport and typed API operations; verify with CLI fixtures.
- [x] 2.2 Implement provider configuration, offer data source, instance lifecycle, and command; verify lifecycle acceptance.

## 3. Integration and validation

- [x] 3.1 Add Bazel targets, README, landing, and generated inventory; build the shared site.
- [x] 3.2 Run lifecycle acceptance, source lint, formatting, OpenSpec, and site checks; inspect representative HTML and lifecycle.json.
- [x] 3.3 Prepare task-owned delivery scope and commit metadata; verify AL identifies github.com/alwaldend/src. Git delivery receipts own publication state.

## 4. Review follow-up

- [x] 4.1 Distinguish explicit null instances from malformed successful responses; verify removal, recreation planning, and state retention through Terraform CLI.
- [x] 4.2 Record the review delivery scope and reasoned reply metadata; verify AL ownership. Git and review receipts own publication and resolution state.

## Archive review

The SDK provides bearer transport. Terraform CLI acceptance covers instance
creation, update, import, deletion and remote absence.
