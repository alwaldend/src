# Forgejo commit signing key

Ensure a signing key at the supplied Vault mount and path, then publish its
public record. The module packages the Vault SSH-key executable. Vault credentials
come from the environment, and private key material stays in Vault.
