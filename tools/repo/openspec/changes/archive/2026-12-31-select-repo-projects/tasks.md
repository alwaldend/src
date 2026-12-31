## 1. Repo selection

- [x] 1.1 Test selection with an unavailable project and verify overlay placement.
- [x] 1.2 Implement group selection and project overlays. Run Repo checks.

## Verification

The fixture initially exported an unavailable project despite the group filter.
The corrected checkout included only the selected source. Its BUILD overlay
replaced the upstream package and changed the checkout identity. An unknown
path was rejected. The unfiltered GrapheneBook platform lock stayed identical.
The manifest tests, integration fixture and lint passed.
