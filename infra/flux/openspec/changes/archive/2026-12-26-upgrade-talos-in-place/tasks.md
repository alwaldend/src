## 1. Upgrade Flux

- [x] 1.1 Separate template selection from existing VM lifetimes.
- [x] 1.2 Implement checked, sequential Talos upgrades with the Xen guest agent.
- [x] 1.3 Test failure and retry paths and document the operator workflow.

## 2. Local upgrade installer

- [x] 2.1 Consume the Images inventory, verify the remote digest and configure registry trust before each upgrade.

## 3. Shared upgrade command

- [x] 3.1 Declare the Flux topology, trusted registry and extension policy through the shared Talos rule and verify read-only operation.

## 4. Share deployment inputs

- [x] 4.1 Use the same cluster definition for Terraform and upgrades and select the published installer target.

## 5. Discover live nodes

- [x] 5.1 Keep the static DNS inventory in provisioning and verify the upgrade target against live Talos membership.

## 6. Cluster-scoped credentials

- [x] 6.1 Keep public endpoints in the repository and publish only credential material to Vault.
- [x] 6.2 Inject credentials for the selected cluster and test the Terraform payload and client configuration.

## 7. Upgrade diagram

- [x] 7.1 Diagram installer publication, live node discovery and the checks between reboots in the Flux documentation.
- [x] 7.2 Add space above and below the upgrade diagram and verify both themes.

## Archive review

The upgrade target covers preflight, retries and node checks. 20cdda5d1
records the in-place Vault credentials migration after the earlier pending
validation entry.
