## Offline acceptance

The mock plan initially failed on the missing policy. The standalone
`//infra/vault/approles/src_infra_dev` Terraform format, validation and test
targets now pass. The policy grants one read matching the packaged dev Yandex
injector. Inspection confirmed the role includes that policy, keeps the general
folder policy disabled and retains its previous grants.

## Deployment on 2026-12-31

The authorized dev AppRole apply installed the scoped policy. The dev YC
runner subsequently authenticated to the intended folder using that grant.
