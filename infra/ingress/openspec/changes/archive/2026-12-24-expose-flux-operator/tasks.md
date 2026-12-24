## 1. Shared ingress

- [x] 1.1 Package Flux DNS and configure the Operator route.
- [x] 1.2 Validate the rendered route configuration.
- [x] 1.3 Require public mTLS and verify HTTPS to the Operator backend.
- [x] 1.4 Verify DC1 HTTPS proxying and preserve existing HTTP routes.

Both rendered HTTP routers verify the same HTTPS backend using the Operator
hostname. Only public ingress requires a client certificate. The DC1 Vault
role allows the exact Operator name alongside the gateway and Nextcloud.

- [x] 1.5 Verify split DNS before alias changes and isolate the watchdog probe.

The pinned Traefik health check returned 404 on the HTTPS entry point.
With a loopback ping listener, both the built-in check and the original
LAN HTTPS health route succeeded in a local exercise.
