## 1. Manage deployment identities

- [x] 1.1 Test the platform build with the registered overlays and a second target.
- [x] 1.2 Compose a shared base and a Harbor overlay and use the parent list in Talos setup.
- [x] 1.3 Verify the rendered identities, namespace protection, target validation and setup allowlist.
- [x] 1.4 Move the base and overlays under platform sync and compare both builds before and after the move.

## Verification

The previous platform build produced no ServiceAccount. The pinned Kustomize build now renders the Harbor namespace and deployer directly. The staged two-target build kept both identities separate, disabled automatic token mounting and protected the namespaces from pruning. The offline check rejected a simulated `flux-system` target. Flux setup tests retained the existing Harbor API allowlist. Moving the deployers under sync produced byte-identical platform and deployer manifests.
