## Context

DC1 DNS currently points application names at their individual guests. Public
ingress runs in Yandex Cloud.

## Decisions

Proceed with a dedicated Fedora guest on XCP-ng. Extending Dev1 would couple
shared LAN routing to developer workloads. A second Kubernetes ingress would
couple it to the Flux cluster and its worker port configuration.

Use the DC1-only DNS record as the source for the guest address and name.
One setup root calls `yc` for the public deployment and `xcp_ng` for the DC1
guest. It reuses public ingress state and maps existing public resource
addresses into the `yc` module.
Use the shared host and Traefik roles with the ingress AppRole and its
Xen Orchestra resource set. The playbook uses one shared inventory and runs
the LAN play before the public play. Each group can be selected with a host
limit. Bind HTTP and HTTPS to the guest
IPv4 address and allow them from the two DC1 LANs. Start with a health router
for the instance hostname and require an explicit route change for each app.

Nextcloud uses the same service hostname and HTTPS backend in both ingress
groups. The DC1 router accepts clients without a client certificate and uses
the existing ingress AppRole's Vault ACME role for its server certificate.
The NAS DNS root controls which ingress clients reach.

## Rollout

Verify address availability before provisioning. Transfer the existing Vault
identity to the ingress AppRole root. Reconcile Vault and Xen
Orchestra prerequisites, then provision the guest, publish private DNS
and deploy the playbook. Verify certificate issuance and the health endpoint
from DC1. For Nextcloud, deploy the ACME policy and route before switching
the NAS DNS alias. The Vault HTTP challenge reaches the new ingress after
the alias changes. Confirm certificate issuance and the Nextcloud response.
