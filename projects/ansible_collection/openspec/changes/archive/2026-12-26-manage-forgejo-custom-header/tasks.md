## 1. Support the custom header

- [x] 1.1 Extend the real-service fixture to verify initial installation, replacement, and unchanged runs.
- [x] 1.2 Detect, stage, and activate an optional header with the existing startup files.

## 2. Verify deployment

- [x] 2.1 Run the controlled-upgrade integration test.

## Archive review

Preflight compares the optional header and stages it before activation.
test_custom_header_activation verifies updates, archive contents and stable
repeat deployments.
