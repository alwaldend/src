## Context

The public gateway also serves unrelated applications. Only the local guest
and its access grants should retire.

## Decisions

Keep the public instance, WireGuard and verified upstream TLS. Remove
the LAN account, enrollment and forwarding exceptions. Keep Xen Orchestra
authentication available for VM deletion, then remove the provider and login.

Use the backend A record's address in the rendered URL and the canonical
hostname for TLS. The gateway resolver returned the old management address
after previously resolving the new IP, which caused a TLS name mismatch.

## Risks

Wait for cached LAN DNS answers to expire before destroying the VM.
Review the plan for unrelated changes and leave the public guest intact.
