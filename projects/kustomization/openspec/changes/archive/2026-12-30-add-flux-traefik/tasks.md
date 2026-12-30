## 1. Add the ingress controller

- [x] 1.1 Implement the reusable controller, explicit class and scoped access.
- [x] 1.2 Verify the rendered image, flags, HTTPS listener and non-root restrictions.
- [x] 1.3 Define all resources locally and verify that the standalone base and Flux overlay render unchanged.

## Verification

The base renders nine objects using only its own directory. The base, Flux overlay and sync manifests were byte-identical before and after removing the upstream example. The integration test follows the Service to the non-root listener and verifies the digest, namespaces and RBAC. A loopback check using the v3.8.3 binary and temporary ports returned OK on the health endpoint and HTTP 404 over TLS without a route. It used no Kubernetes credentials.
