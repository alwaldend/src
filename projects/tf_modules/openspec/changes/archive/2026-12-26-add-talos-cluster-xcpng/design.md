## Boundary

The module owns the cluster identity, node disks, static NoCloud networking,
machine configurations and bootstrap. Callers manage DNS, API endpoint
availability, provider authentication, protected state and the destination
Vault path. The module writes the Talos credentials and Kubernetes CA
directly to Vault KV v2 using its write-only field.
Machine patches supply site policy without a dependency on project inventories.

## Verification

The module test uses local Talos machine configuration generation, mocked
Vault and Xen Orchestra objects and overrides for remote Talos operations. Seven
scenarios exercise independent node roles, adding a worker with a newer
template, multi-member bootstrap, missing and invalid bootstrap choices,
duplicate addresses, Vault destinations and an unusable gateway. No replacement cluster was
provisioned.
