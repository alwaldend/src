## 1. Configure XCP-ng storage

- [x] 1.1 Extend the packaged SMB bootstrap and configure repositories, resource-set delegation and scoped ACLs across the canonical AppRole group.
- [x] 1.2 Document rollout order and validate the Terraform configuration and packaged bootstrap offline.

## Archive review

pools.tf assigns dedicated storage to resource sets. approle_storage.tf limits
administrator ACLs to synchronized OIDC users.
