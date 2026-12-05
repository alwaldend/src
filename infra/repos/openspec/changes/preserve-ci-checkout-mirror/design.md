## Design

Use the existing reverse-domain name and public upstream URL to retain the
current Forgejo resource key. Let the catalog declare an upstream pull mirror and override the Actions and
branch deletion settings. Keep the existing defaults for other repositories.
Verify the existing mirror produces no changes in the owning Terraform plan.
