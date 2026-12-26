## Decisions

Talos bootstraps the Traefik namespace alongside administrator access.
Keep the cluster-wide Pod Security defaults. Scope a validating admission
policy to that namespace to reject privileged containers and limit host
port use to TCP 443. Keep namespace writes restricted to infrastructure
administrators.

Install the mirrored chart as a DaemonSet. The CNI maps TCP 443 to
Traefik on 8443. Stop the old pod before requesting the same host port.
The public gateway still authenticates clients and verifies upstream TLS.
