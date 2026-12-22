## Offline verification

The Terraform tests supply an offer ID and mock the Vast.ai instance response.
They verify launch settings, network requirements, SSH forwarding, the IP
certificate and Vault login. A missing HTTPS mapping blocks issuance.
The provider acceptance suite exercises the shared offer query through the
application module against a local API fixture.

No live AppRole, rental, certificate installation or GPU inference is required.
