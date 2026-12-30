## Decisions

Depend on `metallb-config` and request its single-address pool by name. The pool owns the IP and the DNS test checks the reservation. Use the existing service and pod network. Install no operator route while UI login is absent.

Traefik needs to watch its own Service to publish ingress status. Add only `flux-system` to the base watch list and bind the discovery role there. Both namespaces must be platform-controlled because the provider watches TLS Secrets.
