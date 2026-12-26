## Context

The VLESS and HTTP clients use different protocols. Existing HTTP listeners route to individual relays.

## Decision

Declare the dedicated HTTP inbound as a separate resource on yc1 port 40250, within the existing Traefik TLS range. Use the Vault-managed `t3code` account and include the listener's tag in the existing Xray balancer rule. The relay-specific listeners keep their existing configuration.

## Migration Plan

Apply the yc1 listener and routing first. Verify authenticated HTTPS CONNECT through the new endpoint before deploying the Secure1 runner configuration.
