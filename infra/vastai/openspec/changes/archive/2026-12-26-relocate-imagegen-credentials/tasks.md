## Implementation

- [x] 1.1 Put token generation and the user Vault write in the existing alwaldend root; remove issuer access from the user rental and the separate root.
- [x] 1.2 Validate offline behavior and prepare a bounded, reviewed state handoff.
- [x] 1.3 Obtain authorization for the exceptional state handoff and in-memory JSON-state processing; preserve the existing key and verify a no-change team plan.
- [x] 1.4 Complete local review and required checks; prepare the checked aggregate for guarded publication. Delivery receipts own remote publication state.

## Team writer identity

- [x] 2.1 Remove recipient Vault authentication, token lookup, Terraform token variable, and aliased provider from the team root.
- [x] 2.2 Verify the team writer delivers the same key to the user KV and the user rental reads it with its own identity.

## Infrastructure component recipient

- [x] 3.1 Destroy the legacy dedicated key and current delivery entry without affecting shared team resources.
- [x] 3.2 Declare fresh component key issuance and delivery to src_infra_image_gen, with full managed-entry deletion on destroy.
- [x] 3.3 Validate and review the replacement desired state without creating its key or a rental.

## Credential-only deployment

- [x] 4.1 Create and deliver only the dedicated component key after the authorized Vault prerequisites; retain all unrelated team resources.

## Archive review

The design records migration and later revocation. The image_gen rental design
confirms delivery of the dedicated credential before membership took over.
