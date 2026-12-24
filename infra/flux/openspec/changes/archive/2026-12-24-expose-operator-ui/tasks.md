## 1. Flux Operator

- [x] 1.1 Configure public and private DNS and allow the required host traffic.
- [x] 1.2 Manage the OIDC UI, TLS ingress, and scoped Vault issuer in Terraform.
- [x] 1.3 Validate the workload, DNS, and host packages and render the charts.
- [x] 1.4 Document Operator access, Vault authentication and certificate renewal, and workload deployment in horizontal and vertical diagrams.
- [x] 1.5 Generate an interactive 3D view from the same network diagram source.
- [x] 1.6 Generate horizontal, vertical, and 3D variants with one Vault node.
- [x] 1.7 Arrange the 3D views from browser ingress down to the Operator and Kubernetes API.
- [x] 1.8 Use the worker's HTTPS NodePort and align the Vault callback with the LAN URL.
- [x] 1.9 Match the cert-manager token audience and Vault issuer validation to the Talos cluster endpoint.
- [x] 1.10 Align DNS, the UI and the Vault callback on standard HTTPS.
- [x] 1.11 Order DNS propagation before HTTP-01 issuance on both gateways.

Both DNS views use the shared ingress alias. The rendered UI origin and Vault
redirect use HTTPS without an explicit port. Live sign-in requires deployment.
