## 1. Repository storage

- [x] 1.1 Add the standalone AppRole and verify its packaged Terraform root.
- [x] 1.2 Test the bucket with a mock provider and implement encryption, versioning and private access.
- [x] 1.3 Document setup and check the rendered Infra index.

## 2. Direct access

- [x] 2.1 Test the explicit readers and separate global administrator credential with mocked Vault identities.
- [x] 2.2 Verify read-only and read/write bucket and KMS permissions using a mock plan.
- [x] 2.3 Document opt-in membership and verify the packaged configuration and rendered page.

## 3. Managed host access

- [x] 3.1 Verify the deployment identity receives only reader access by default.
- [x] 3.2 Document provisioning order and the host mount contract.

## 4. Bucket capacity

- [x] 4.1 Set the 1 TB limit and verify the planned size with a mock provider.
