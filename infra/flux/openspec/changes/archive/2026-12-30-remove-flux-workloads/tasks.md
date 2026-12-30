## 1. Retire the deployment

- [x] 1.1 Confirm the workload-only destroy plan, remove the releases and verify the backend is empty.
- [x] 1.2 Recheck and remove the approved leftovers and verify the retained cluster.
- [x] 1.3 Remove workload IaC, charts, sync root and release-only build targets, then update the deployment notes.
- [x] 1.4 Validate the retained setup, AppRole and DNS roots, consumers and documentation.

## Verification

On 2026-12-30 the interactive workload apply destroyed nine Helm releases and one Vault issuer configuration. A second destroy plan found no objects. After cleanup the API was ready, the single node was Ready and all seven system pods were Running. Only four built-in namespaces remained. No CRDs or persistent volumes remained. Two inactive cert-manager leader election leases in kube-system were outside the cleanup scope.

The retained cluster, AppRole, DNS and related consumer tests passed. The build accepted all three remaining Terraform entry points. No active reference to the removed workload package or its charts remains.
