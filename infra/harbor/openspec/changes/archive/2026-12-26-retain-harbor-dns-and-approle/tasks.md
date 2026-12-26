## Source cleanup

- [x] Remove the deployment packages and update the fleet inventory consumer.
- [x] Move the Vault definitions and preserve DNS and shared memberships.
- [x] Validate the retained Terraform roots, DNS records, and consumers offline.

## State transfer

- [x] Move and verify all 40 live Harbor bindings, then remove the temporary declarations.

## Historical outcome

The Harbor baseline already contains just the retained DNS and AppRole
contract. The retirement receipt records transfer of 40 Vault bindings.
