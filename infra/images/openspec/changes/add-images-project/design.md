## Context

The Infra index discovers documented infrastructure packages, and Vault
administrators manage standalone AppRoles through their own Terraform roots.

## Decisions

- Add a project-local AL configuration that extends the shared Vault
  authentication and selects `src_infra_images`.
- Use the shared AppRole module with a dedicated Vault HTTP state path.
  Members of `global_admins` can issue SecretIDs. The role uses the module's
  standard KV policies and requires no cloud, PKI, or publishing permissions.
- Register the Terraform package in Vault's AppRole state package group so
  it can use the administrative configuration and backend.
