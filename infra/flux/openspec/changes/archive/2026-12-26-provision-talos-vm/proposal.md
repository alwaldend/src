## Why

Replace the retired Fedora/K3s VM with a Talos control-plane VM for Flux.

## What Changes

Grant the existing Flux Xen Orchestra identity access to the pinned Talos
template. Use Terraform to generate the machine configurations and client credentials,
publish the client credentials in Vault, and provision the VM on the
existing host address with its templated machine configuration available at
first boot. Restrict the Kubernetes API port to cluster traffic and named
clients. Support explicit replacement of the VM and its cluster identity.
Retire the K3s bootstrap and have the Helm launcher use the private Kubernetes
API with Vault OIDC and the generated CA.
Bootstrap etcd through the Talos provider when the setup root provisions the
single control-plane VM or replaces its disk by replacing the VM.

## Capabilities

### Modified Capabilities

- `infra-flux` provisions a Talos virtual machine for the Flux cluster.
