## 1. Browser tool

- [x] 1.1 Implement local report import, candidate review, and paced unfollows.
- [x] 1.2 Document installation, interaction thresholds, and stop conditions.

## 2. Validation

- [x] 2.1 Verify the browser workflow with an offline X fixture.
- [x] 2.2 Verify the Bazel package and OpenSpec workspace.
- [x] 2.3 Register the README with the shared documentation build.

## Verification

- The offline browser test covers manual review, numeric ID matching, mutual
  follows, the interaction threshold, scrolling, HTTP 429, and the retry
  delay. It writes a verification receipt to the Bazel test outputs.
- The userscript stops when a viewport cannot be verified. It records a
  detected rate limit before proceeding to another confirmation, including
  when a request succeeds while an unrelated X request is rate-limited.

## Archive review

The userscript verifies the account and dialog, requires explicit start, skips
mutual follows and enforces a cooldown. Offline tests cover the workflow.
