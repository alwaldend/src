## 1. Terraform usage tracking

- [x] 1.1 Add usage tracking control and enable it in the example.
- [x] 1.2 Verify creation, refresh, and in-place toggling with MLflow.

## Archive review

The provider sends usage_tracking on creation, preserves it on unrelated edits
and reads changes back. Verified flag changes retain the endpoint ID.
