## 1. Harbor infrastructure

- [x] 1.1 Apply the two DC1 DNS records and confirm resolution and convergence.
- [x] 1.2 Define the setup root, Vault and Xen Orchestra integration and restricted API access.
- [x] 1.3 Exercise local Talos configuration generation with remote operations mocked and document deployment order.

## DNS verification

The DNS apply added only the node A record and API alias. The DC1 resolver
and dev1 resolved the API name to 192.168.10.51. Both previous records
still resolve to 192.168.10.50. The following full plan had no changes.

## Offline verification

The bootstrap test generated Talos configuration locally with remote
operations mocked. It caught the missing Flux address before the firewall
rule was completed. The final test verified one VM, DNS, sizing, API access
and the Harbor Vault administrator binding. Both setup runners include
the DNS inputs, Talos module, Vault issuer and isolated backend.
No live setup or Xen Orchestra apply was performed.
