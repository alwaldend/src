## 1. Provider import

- [x] 1.1 Write Terraform CLI failure scenarios before implementation and verify the existing provider rejects the successful import case.
- [x] 1.2 Implement credential-free owned-team import and verify import, no-change planning, refused destruction, external absence, and existing creation lifecycle through acceptance tests and operation artifacts.
- [x] 1.3 Document the null credential and destruction limits and verify source quality, affected lint, and owner OpenSpec validation.

## Archive review

TestTeamImport covers read-only import and guarded deletion. Account
reconciliation records the expected refusal without management credentials.
