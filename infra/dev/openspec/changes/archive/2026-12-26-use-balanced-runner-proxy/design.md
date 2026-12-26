## Context

Runner jobs connect to a loopback HTTP proxy. A systemd service forwards traffic over TLS to yc1 and verifies the peer hostname.

## Decision

Change the TLS upstream port to the dedicated yc1 HTTP listener. Reuse the current job environment, bypass rules, and Vault credential.

## Migration Plan

Confirm the yc1 listener works before deploying the runner configuration. If the runner cutover fails, restore its previous upstream port.
