## 1. Authentication recovery

- [x] 1.1 Add a CLI integration fixture before implementation for API failure in both Git modes, checking error preservation, credential redaction, single preflight, and unchanged Git state; verify its repeatable test log.
- [x] 1.2 Add conditional HTTP 401 recovery guidance and update the delivery skill, docs, and evaluation cases; verify package tests and offline evaluation configuration.

## 2. Delivery

- [x] 2.1 Format, regenerate skill discovery, validate OpenSpec, run repository quality and affected semantic lint, and review the complete candidate; retain sanitized evidence.
- [x] 2.2 Establish a resumable delivery handoff with the inspected destination, task-owned path scope, commit message, and verification commands; let local AL receipts own publication and remote-review state.

## Archive review

TestGitHubPreflightFailureStopsCLI and the authentication reference
distinguish API credentials from transport and execution context failures.
