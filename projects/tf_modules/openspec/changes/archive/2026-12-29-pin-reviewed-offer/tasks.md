## 1. Offer selection

- [x] 1.1 Return a plan-time offer ID, with an opt-in empty result for retained rentals.
- [x] 1.2 Verify the shared module through Terraform with changing offer order and an empty market.

## Verification

The provider's TestReviewedOffer fixture confirmed a stable ID on creation and replacement. An empty market allowed certificate renewal but blocked a new allocation and replacement. The module formatting check and ComfyUI Terraform tests passed.
