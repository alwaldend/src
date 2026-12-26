## 1. Implementation

- [x] 1.1 Add template protocol support and preserve existing behavior.
- [x] 1.2 Verify failure cases and lifecycle through offline Terraform acceptance.

## 2. Delivery

- [x] 2.1 Complete scoped checks, local review, and delivery gates.

## Archive review

pkg/client/template.go requires one complete hash match and checks options. An
omitted template hash stays out of the creation request.
