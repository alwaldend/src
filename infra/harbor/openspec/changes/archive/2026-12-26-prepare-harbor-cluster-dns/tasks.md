## 1. Harbor cluster skeleton

- [x] 1.1 Test the private API alias, distinct node and registry addresses and existing records against the normalized DNS inventory.
- [x] 1.2 Add the DC1 node and API records and document single-node Talos and central Flux ownership.
- [x] 1.3 Run offline DNS lint, Terraform and repository DNS tests and inspect the resulting records.

## Verification

The provider-free Terraform test failed against the two retained records
because the node and API keys were missing. It passed with the new names.
DNS lint reported four DC1 records. The seven offline DNS tests passed,
including Terraform validation and the repository ownership checks.
No live DNS or cluster operations ran.
