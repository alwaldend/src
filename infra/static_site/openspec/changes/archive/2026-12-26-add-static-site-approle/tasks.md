## 1. Bootstrap

- [x] 1.1 Add project documentation, AL authentication and the standalone AppRole root and check the rendered Infra index.
- [x] 1.2 Register the root and its entity with Vault and verify the offline Terraform and OpenSpec checks.
- [x] 1.3 Document the guest's storage credentials and public access boundary.
- [x] 1.4 Check the documented IMDSv2 settings, credential refresh and bucket permissions against the provider and client interfaces.
- [x] 1.5 Update the runtime contract to use IAM bearer tokens after the AWS metadata session failed in the guest.

## Archive review

The standalone AppRole joins the shared group. The guest uses GCE-compatible
IAM metadata and separate read-only and ACME grants.
