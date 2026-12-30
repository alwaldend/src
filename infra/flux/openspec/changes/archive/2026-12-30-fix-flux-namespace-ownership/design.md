## Decisions

Terraform creates the namespace before the Operator can run. Let that root retain it. Remove only the generated copy with a named strategic merge patch inside the FluxInstance. Keep the existing provider address and apply the namespace protections before changing the inventory.

Ignoring changes would leave the provider without the manifest it uses to calculate later updates. Restoring the annotation alone fails again on the next Operator cleanup.

## Migration

Confirm prune protection on the live namespace. Follow the workload root's recovery instructions if the annotation is already missing. Check the namespace UID, FluxInstance inventory and a refreshed plan after reconciliation.
