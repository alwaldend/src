# Xen Orchestra image-backed VM

Resolve a published boot VHD by digest and reconcile an image-backed VM through
the Xen Orchestra configuration executable provided by the module. Pass the Xen Orchestra
object IDs and the persistent ACME disk settings. The lookup is read-only.
Changing the digest or resolved boot VDI re-runs VM reconciliation. Xen
Orchestra and Vault credentials come from the execution environment.
