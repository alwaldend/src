## 1. Register MetalLB

- [x] 1.1 Test the platform reconciliation chain, rendered installation and pool against DNS and image inventory.
- [x] 1.2 Add the single-node overlay, pool and ordered Flux registrations.
- [x] 1.3 Document the scope and verify offline builds and tests.

## Verification

The render test failed on the empty sync and again when both memberlist ports remained. It passed after the speaker retained only its metrics port. Both Flux paths build offline. The installation has 26 resources, the configuration has one pool and one advertisement, and the pool matches the DC1 reservation. Terraform bootstrap tests still pass. Live address allocation requires a future ingress Service.
