## 1. Worker readiness and renewal

- [x] 1.1 Check the rental plan and every generated profile, then verify that an unexpected daemon exit fails the worker while ordinary cancellation remains clean.

## Verification

The mocked root verified both direct mappings and the shared search constraints. The worker tests preserved SSH failure and clean cancellation. All 18 profiles matched the previous catalog except for the image tag. An offline Podman run accepted SSH and returned 690 nodes from the CPU backend.
