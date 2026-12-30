## 1. External Secrets integration

- [x] 1.1 Verify the offline rendering and the Vault grant before enabling the sync stages.
- [x] 1.2 Register External Secrets and deliver the Operator web configuration.

## Verification

The render test first failed on the missing platform registration. The packaged test now passes. Validation against the release CRD schemas accepted both resources and rejected unknown fields. A mocked Vault plan checked the dedicated account, audience and policy. Live login requires the AppRole deployment and reconciliation.
