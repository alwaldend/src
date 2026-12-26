## 1. Role

- [x] 1.1 Extract service configuration, defaults and restart handling.
- [x] 1.2 Validate packaged role loading and inventory variables offline.
- [x] 1.3 Install an optional VMUI dashboard definition and verify the service command with and without a caller-supplied dashboard.

## Archive review

The role validates the scrape configuration with the installed binary, handles
optional VMUI dashboards and waits for the loopback health endpoint.
