## 1. Provide the chart archive

- [x] 1.1 Resolve the existing Traefik inventory and verify the packaged dependency.

Bazel built the mirror target and its consumer. The bundled Traefik
archive matched the inventory SHA-256. Module resolution left the lock
file unchanged.
