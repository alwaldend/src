# Host Codex instructions

Test Codex model, provider, authentication, and shared-configuration
migrations in an isolated opt-in profile before changing a shared default.
Breaking global configuration is especially harmful on a host with concurrent
users or agents.

Define persistent host configuration in the alwaldend/src repository's
`infra/dev` Ansible configuration first. Deploy it through the owning playbook
only when the user authorizes the specific operation and target host.
An imperative exception requires explicit approval for that exact change.
Record its scope and how it is reconciled in Ansible.
