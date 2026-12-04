# Forgejo runner registration

Register runners at creation and cache their credentials in the selected Vault
records. Supply a map of stable registration keys. The module packages the
Forgejo runner registration executable. Forgejo and Vault credentials come from the execution
environment. Removing a registration from Terraform retains it in Forgejo
and Vault.
