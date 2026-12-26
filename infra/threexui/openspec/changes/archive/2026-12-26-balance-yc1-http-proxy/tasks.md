## 1. Configure the HTTP listener

- [x] 1.1 Add a yc1 HTTP proxy inbound that shares the existing Mullvad balancer.
- [x] 1.2 Validate Terraform with the backend disabled, check formatting, and verify the endpoint fits the declared TLS forwarding range.

## Archive review

The yc1 declaration enables a dedicated authenticated listener. Node routing
assigns it to the shared balancer and preserves per-relay routes.
