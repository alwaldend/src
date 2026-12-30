## Decisions

Use two local Flux Kustomizations. Wait for the controllers and webhook before the issuer. Let cert-manager request a short-lived token for one ServiceAccount in `flux-system`. Vault uses that token for TokenReview. Trust the public server CA in the controller alongside system roots.

The AppRole root keeps the mount, role and signing policy. Cluster setup already owns the endpoint and CA and can keep Vault's backend configuration in sync without an additional provider or credentials. Removing the old Terraform resource dropped its state entry while Vault retained the configuration.

## Risks

The issuer needs the existing Vault configuration. A read-only check on 2026-12-30 confirmed the current endpoint, issuer and CA match and no reviewer token is stored. Future clusters need setup before Git sync. No TLS Secret is created until a Certificate is requested.
