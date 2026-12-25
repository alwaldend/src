## Decisions

Use the same full name for singleton resources of different kinds.
Include the namespace in cluster-scoped RBAC names. Derive account
references through the shared helper and supply the UI group from the
installation. Keep the release and namespace stable. Change the Vault
binding before installing the new issuer, then verify certificate renewal.
