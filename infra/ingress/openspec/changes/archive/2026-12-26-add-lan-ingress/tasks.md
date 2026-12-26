## 1. Declare the instance

- [x] 1.1 Add the DC1 DNS record and XCP-ng guest.
- [x] 1.2 Add the LAN group to the existing playbook and document the rollout.
- [x] 1.3 Validate the declarations and representative rendered configuration.
- [x] 1.4 Update and render the ingress architecture diagram.
- [x] 1.5 Consolidate the inventory and validate the setup root with both modules.
- [x] 1.6 Run LAN ingress before public ingress by default and verify host limits.
- [x] 1.7 Package the ingress AppRole root and document the state transfer.

The packaged playbook listed the LAN host first and the public host second.
Each group limit selected only its corresponding host. All 11 public resource
addresses have a state move into the `yc` module. A pinned Traefik loopback
exercise confirmed the HTTP redirect, HTTPS health response, and rejection of
unmatched hosts and paths. It used dummy ACME inputs and a local listener.

## 2. Route Nextcloud through DC1

- [x] 2.1 Reuse the public Nextcloud target and extend the DC1 ACME role.
- [x] 2.2 Verify the delivered route after the NAS DNS cutover.

## Archive review

The LAN play precedes public ingress. Private DNS, CA health checks and the
shared Nextcloud service are configured for the two gateways.
