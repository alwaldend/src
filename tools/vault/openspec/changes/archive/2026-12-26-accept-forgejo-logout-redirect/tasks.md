## 1. Logout response compatibility

- [x] 1.1 Extend the existing protocol fixture to cover HTTP 303 and observe failure before the implementation change.
- [x] 1.2 Accept 303 while preserving session verification; run the fixture, lint, and a live read-only mirror command.

## Archive review

TestLogoutVerifiesRetainedSession covers both 200 and 303 responses and checks
session invalidation.
