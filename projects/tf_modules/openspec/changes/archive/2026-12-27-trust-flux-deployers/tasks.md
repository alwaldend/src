## 1. Configure and verify

- [x] 1.1 Cover default trust, opt-out and isolation of workers with offline tests.
- [x] 1.2 Enable scoped JWT authentication by default on control planes with a flux_disabled opt-out. Reuse common API authentication and firewall configuration.
- [x] 1.3 Document deployment prerequisites and verify the resulting configuration.

## Verification

Generated control-plane and worker machine configurations with the real
Talos provider and mocked external operations. Checked the full JWT
mapping, Vault CA and groups, firewall subnets, disabled lookup, discovery
paths and rejection of reserved target namespaces.
No live change or end-to-end authentication test was performed.
