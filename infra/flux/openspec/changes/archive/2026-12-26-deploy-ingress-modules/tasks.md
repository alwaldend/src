## 1. Implementation

- [x] 1.1 Provision the single Talos node and verify the API.
- [x] 1.2 Install and verify Flux, MetalLB, Traefik and the certificate issuer.
- [x] 1.3 Switch the DC1 alias and public upstream and verify both routes.
- [x] 1.4 Verify the five state bindings, remove the moves and recheck full plans.

## Verification

- The setup plan converged after creating the single Talos VM. Kubernetes
  reported controlplane1 Ready. FluxInstance reconciled v2.8.5, all seven
  controllers were available, and both the issuer and certificate were Ready.
- MetalLB reported the Traefik layer 2 announcement on controlplane1.
  The Service exposed only 443/TCP on 192.168.10.65. HTTPS returned 200
  with verified TLS from DC1 and from the public gateway over WireGuard.
- RouterOS updated the existing DC1 alias in place, added the ingress A
  record and removed the retired worker. Public DNS kept the gateway.
  The scoped Traefik play completed with zero failures or unreachable hosts.
  The active upstream used HTTPS on the MetalLB address and port 443.
- Public TLS presented the Operator's Let's Encrypt certificate and
  required a client certificate. The private API rejected anonymous
  requests and the login redirect selected Vault and the Operator callback.
  An authenticated browser session was outside this verification.
- Full workload and DNS plans refreshed all five destination addresses
  with no changes before and after removing the moves. The four Helm
  bindings were created directly at the new addresses on this fresh cluster.

## Operational follow-up

The ingress Ansible wrapper needed the same pinned SSH server CA used by
the ingress SSH target. A temporary known-hosts file and strict checking
allowed the rollout. The ingress owner can wire the shared CA into the
playbook and verify that it connects without extra SSH arguments.
