## Nextcloud cutover on 2026-12-26

The public-only Ansible dry run proposed a change to the watched routing
file. The deployment was limited to the public inventory and Traefik tag.
The gateway verified the Nextcloud certificate and returned HTTP 200 for
the status request to the upstream over WireGuard.

A subsequent lookup supplied the old management address despite correct
authoritative answers. The gateway rejected its certificate. Rendering the
upstream IP directly from the backend A record removed that resolver
dependency. The deployed route uses the dedicated app IP on port 443,
the public Nextcloud TLS server name and required client certificates.
The service stayed active without a restart.

The DC1 alias moved to the NAS. Ingress DNS replaced the local alias with
the public address and removed the VM record. Both DNS views were checked.
A request without a client certificate was rejected at the public gateway.
The upstream and the public TLS boundary were checked separately.

## Retirement

After the previous ten-minute DNS lifetime had passed, the reviewed setup
apply destroyed only the DC1 VM. The ingress AppRole apply removed two
certificate roles, two policies and two groups. A scoped module apply
cleared the four obsolete Terraform data sources without changing live
resources. The Xen Orchestra login and provider were removed from ingress.
The public VM remains in state. Local HTTPS and public mTLS rejection were
checked again after removal. The last Ansible dry run showed no changes.

Ingress DNS and Vault plans are clean. The full setup plan still proposes
six paused Flux routing resources, two WireGuard changes and one KMS
change. None were applied.
