## 1. Allocation

- [x] 1.1 Reproduce an offer change between planning and allocation in the offline Terraform fixture.
- [x] 1.2 Preserve the reviewed ID without requiring spare capacity during certificate retries.
- [x] 1.3 Validate creation, retention and replacement with the real Terraform CLI.

## Verification

The loopback Terraform test reproduced an inconsistent final plan when offer 29 overtook 17. TestReviewedOffer now records 17 on creation and renewal, then 29 on replacement in reviewed-offer.json. Each allocation searched once. Release made no marketplace request. No live capacity was rented.
