## Context

The Flux Operator chart has a separate Vault OIDC client for browser access.

## Goals / Non-Goals

- Keep the Operator application objects in the Flux Terraform workload root.
- Renew backend certificates without storing a Vault login secret on the cluster.

## Decisions

- Run Traefik on the worker's pod network and publish HTTPS as a NodePort
  with local endpoints only. Both gateways terminate TLS and open verified
  HTTPS connections to the worker. Public ingress also verifies the client
  certificate. The UI base URL and Vault callback share the default HTTPS origin.
- cert-manager authenticates to Vault with a short-lived service account token.
  Vault reaches the Kubernetes API over the private LAN and verifies it
  against the cluster CA published by bootstrap. Only the cert-manager issuer
  service account can use the signing role.
  Its certificate request includes the Operator hostname as the common
  name and a DNS subject alternative name.
- Use the standard Kubernetes view role, which excludes Secret access, and
  prefix UI identities independently of the cluster API administrator group.

## Risks / Trade-offs

Vault certificate issuance requires TCP 6443 from the Vault host. The host
firewall scopes this exception to Vault. The workload root manages the Vault
auth endpoint configuration after the API is available.
