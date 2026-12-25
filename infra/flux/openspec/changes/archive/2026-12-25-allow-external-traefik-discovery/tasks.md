## 1. Access

- [x] 1.1 Test and restrict API access to the existing sources plus both gateways.
- [x] 1.2 Render and check isolated gateway reader permissions.

## Evidence

The mocked setup test failed without the two gateway hosts and passed
with the exact TCP 6443 source set. Helm rendered two accounts with token
automount disabled, one Role and one RoleBinding. The four resources were
scoped to infra-ingress-traefik-discovery and the rules granted only get, list and watch
for the four discovery resource types. No live changes were requested.
