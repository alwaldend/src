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

## 5. Project writers

- [x] 5.1 Test and provision distinct project credentials and prefix grants.
- [x] 5.2 Consolidate the four production writers under the media project and verify isolation with a mock provider.
- [x] 5.3 Apply the approved media writer replacement and verify both Terraform roots.

On 2026-12-20 the AppRole and storage applies replaced the Prompt Factory,
Reimu Fumo, Series of Tubes and Sunrise writers with one writer scoped to
`projects/media`. Reader access and stored objects were unchanged. Both
follow-up plans reported no changes.

## 6. Immutable uploads

- [x] 6.1 Require create-only uploads even when the writer group is empty.
- [x] 6.2 Suspend native versioning and pin revisions by SHA-256.

## 7. Architecture diagram

- [x] 7.1 Show both development hosts together, with a common build path showing repository cache hits and misses and a separate project upload path. Verify both themes on the rendered infrastructure page.

## Archive review

The Terraform root sets a 1 TB private encrypted bucket with suspended
versioning, conditional writes and read-only or prefix-scoped grants.
