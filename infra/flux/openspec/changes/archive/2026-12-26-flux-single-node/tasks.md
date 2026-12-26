## 1. Restore the Flux cluster

- [x] 1.1 Test the single-node setup, API access and workload placement offline.
- [x] 1.2 Connect the Talos module to Flux DNS, XCP-ng and Vault through the setup root.
- [x] 1.3 Retire the worker assumption and verify the workloads and diagrams.

## Evidence

The Flux Bazel tests generated the Talos configuration locally and checked
the setup inputs, firewall, OIDC binding, Helm plan and HTTPS NodePort.
The rendered site includes the Flux setup page and both updated diagrams.
Guest memory behavior and live connectivity remain unverified.
