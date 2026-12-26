## 1. Implementation

- [x] 1.1 Declare the Vault policy and assign it to `global_admins` through a llama-specific reader group.
- [x] 1.2 Validate the AppRole Terraform root and this change record.

## Archive review

The dedicated web reader in approle/main.tf grants the global administrators
read access to the exact login and metadata paths.
