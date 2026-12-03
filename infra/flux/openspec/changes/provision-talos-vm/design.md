## Decision

Specify the NoCloud template label directly in the VM lookup and the Flux
resource-set inventory. Use the existing network and the address owned by
Flux DNS. The Talos provider manages the cluster secrets independently of
the VM's lifecycle. Terraform derives the control-plane and client
configurations from these secrets, supplies the machine YAML as sensitive
NoCloud user-data, and publishes the
client configuration, Kubernetes endpoint, and Kubernetes CA at the existing
Flux Vault KV path. Workload deployments use the private endpoint with Vault
OIDC. The protected Vault backend stores the machine secrets and VM provider state.

Render the site-specific machine settings from YAML templates. Limit TCP
port `6443` to node-local and pod traffic, the worker, dev1, Vault, and VictoriaMetrics.
The kubelet uses anonymous `/livez` and `/readyz` health checks.

Set the node's upstream DNS in a Talos `ResolverConfig` on the NoCloud drive.
The guest reads it at provisioning. Later DNS changes take effect when the
VM is explicitly replaced.

Verify the node responds to the Talos management API with its client
credentials. The setup root bootstraps etcd through the authenticated Talos
API. It ties the cluster resource to the VM ID because replacing the only
control-plane VM also replaces its etcd disk. Workload deployment follows
after the Kubernetes API is ready.
Use role-based hostnames for the control plane and worker. Both nodes use the
same cluster endpoint and receive role-specific machine configurations. Only
the control plane bootstraps etcd.
The [workload root](../../../tf/README.md) needs schedulable capacity and a
Pod Security-compatible Traefik service that accepts HTTPS on port 443.

## Deployment record

On 2026-12-02 Terraform replaced the VM, boot disk, and cluster identity
at `192.168.10.60`. Xen Orchestra reported VM
`66ebd685-4549-4233-aa22-2262ebfad3d0` and boot disk
`264d8188-87d9-4884-a7f9-a034b582f6cf`. The Vault client trusted a
different management CA and authenticated to Talos v1.14.7. The next
setup plan reported no changes.

The node's input and prerouting chains contained the configured sources
and TCP port. From dev1 the node returned a TCP refusal on the unbootstrapped
API. From the XCP-ng host the connection timed out while port 50000 remained
reachable. The workload launcher obtained the private endpoint, Kubernetes CA,
and a Vault OIDC token for the expected audience and administrator group.
