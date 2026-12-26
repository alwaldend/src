## Context

The Router1 export records the enabled NTP server and the wired LAN's UDP 123 access. A live NTP reply reported stratum zero and reference ID `INIT`.

## Decisions

Manage only the NTP client and server singletons through the pinned RouterOS provider. Use Cloudflare, VNIIFTRI, and MSK-IX after verifying that all three reply with synchronized time. Keep the existing firewall boundary. Disable the mode that advertises the router's own clock as valid when upstreams are unavailable.

The NTP root reuses the router administrator credential with its own Terraform backend, so the apply does not reconcile DNS or accounts.
