## 1. Grafana infrastructure

- [x] 1.1 Package VM provisioning, DC1 DNS, and component authentication.
- [x] 1.2 Deploy Grafana and Traefik with Vault OIDC and a local recovery login.
- [x] 1.3 Document deployment and run offline validation.
- [x] 1.4 Use the collection role, correct Vault browser authorization, and allow the VictoriaMetrics scrape.
- [x] 1.5 Keep the AppRole root with Grafana and validate the preserved Vault backend and authentication.
- [x] Publish the ingress DNS aliases and allow the shared ingress guest connection.
- [x] Allow the Grafana SELinux domain to reach Vault TCP 8200 and validate the packaged policy.
- [x] Manage the VictoriaMetrics data source and repository-path dashboards through the Grafana Terraform root.
- [x] Match Grafana's password-file whitespace handling when Terraform authenticates with the same Vault credential.
- [x] Publish a Grafana architecture diagram with DC1 and guest boundaries and service hostnames.

## Archive review

The guest playbook installs Grafana and its SELinux policy. Terraform declares
the Vault-backed data source, project folders and dashboards.
