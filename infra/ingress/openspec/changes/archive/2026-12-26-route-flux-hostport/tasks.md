## 1. Route the Operator

- [x] 1.1 Cover the rendered HTTPS upstream and TLS settings with an offline test.
- [x] 1.2 Consume the Flux host port, update the gateway documentation and verify the package.

The route test failed on the old upstream port. Both Ansible tests passed
with port 443, including the client certificate and TLS server name checks.
