## 1. Implementation

- [x] 1.1 Move and generalize the rental module and migrate the ComfyUI and Forge wrappers.
- [x] 1.2 Verify the affected offline workflows.
- [x] 1.3 Extract offer selection for shared and direct rentals and verify both paths.

## Archive review

vastai_offer/main.tf centralizes read-only filters and offer selection for
direct and application-specific instance callers.
