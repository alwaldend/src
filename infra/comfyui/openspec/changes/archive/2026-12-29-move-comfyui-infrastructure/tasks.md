## 1. ComfyUI project move

- [x] 1.1 Move the rental, worker, evaluator and documentation to `infra/comfyui` with a dedicated ComfyUI identity and backend.
- [x] 1.2 Verify the affected targets and references offline.

## Verification

The worker and evaluator resolve the same Docker Hub tag. The generated registry retains all 18 model and three hardware profiles. Mocked rental tests verify the new label, web login and certificate role.
