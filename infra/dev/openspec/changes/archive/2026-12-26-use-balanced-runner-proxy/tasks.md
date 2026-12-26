## 1. Configure the runner upstream

- [x] 1.1 Select the dedicated yc1 HTTP proxy endpoint in Secure1 group variables.
- [x] 1.2 Validate Ansible syntax and verify the configured port matches the yc1 listener.

## Archive review

The secure1 variables use the yc1 balancer on port 40250 and the proxy service
verifies its TLS identity.
