## 1. Identity declarations

- [x] 1.1 Add the project role using its standard namespace policy; remove the custom cross-role handoff grant and verify formatting and declared scope.
- [x] 1.2 Verify offline packaging and record the deployment prerequisite without claiming a live apply.
- [x] 1.3 Review and apply a saved plan scoped to the provider project's AppRole and its required dependencies.

## Current behavior at archive

Project role, credential and backend remain isolated. The provider records
bootstrap acceptance, but the original writer is historical.
