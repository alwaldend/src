## Decisions

Use the existing flux-kubernetes mount and a short-lived TokenRequest with the Vault role and API audiences. Vault reviews the same token. Keep the signer separate. Read the identity client endpoint with a namespaced VaultDynamicSecret. Only the ExternalSecret template writes the web configuration.
