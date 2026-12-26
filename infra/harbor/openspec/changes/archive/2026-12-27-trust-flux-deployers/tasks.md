## 1. Configure and verify

- [x] 1.1 Cover the read policy, administrator access and firewall scope with offline tests.
- [x] 1.2 Use default Flux trust and grant the Harbor setup identity read access to a dedicated public issuer record.
- [x] 1.3 Document deployment prerequisites and verify the resulting configuration.

## Verification

Verified the exact read-only Vault policy in the mocked AppRole plan.
Generated Talos configuration offline with a mock issuer and confirmed
the Harbor deployer username alongside the existing administrator binding.
No live change or end-to-end authentication test was performed.
