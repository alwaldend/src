## 1. Expose Traefik on the single node

- [x] 1.1 Test namespace isolation, host ports, internal Service and rollout settings.
- [x] 1.2 Bootstrap the dedicated namespace and configure the chart and admission policy.
- [x] 1.3 Verify the pinned chart and update deployment notes and diagrams.

The original configuration failed both updated Terraform tests. The new
configuration passed the setup, workload and gateway tests. Offline Helm
rendering of Traefik 41.0.1 confirmed one TCP host port, UID 65532, all
capabilities dropped, a ClusterIP Service and a rolling update without
surge. The policy and binding rendered for the Traefik namespace. No live
admission or network checks were performed.
