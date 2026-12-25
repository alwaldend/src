---
title: Flux workloads
---

Terraform installs the Flux Operator using the mirrored Forgejo chart and
image, then applies the FluxInstance after the operator is ready. The instance
uses the distribution embedded in the operator and pulls controller images
from Forgejo. The chart and images support anonymous reads.

The workload root also installs cert-manager with its CRDs and Traefik on
the worker's pod network. Both pull their pinned charts
and images from Forgejo. Publish the
[Helm charts](../../../third_party/README.md#mirror-release-artifacts) and
[OCI images](../../images/README.md#oci-images) separately before applying
the workload root. The image inventories also supply the Flux CLI version
used to select the controller distribution.

Apply the [VM setup root](../tf_setup/README.md) to bootstrap Kubernetes
and check API readiness before using this root. Talos installs the cluster
administrator binding for the Flux AppRole's Vault group during bootstrap.
Run the workload targets from dev1, which can reach the private Kubernetes API on TCP 6443.
Terraform reads the API endpoint from the shared cluster declaration.
AL injects the Kubernetes CA published by the VM root to Vault.
Helm connects directly and authenticates with a Vault OIDC ID token.

The control plane retains the default `NoSchedule` taint. Verify that
`worker1` is Ready before applying the workload root. Apply the
[Flux AppRole root](../approle/README.md) to register the UI callback and
the [Flux DNS root](../dns/README.md) to publish the LAN hostname.

```sh
bazel run //infra/flux/tf:tf.plan
bazel run //infra/flux/tf:tf.apply
```

Helm waits for the operator deployment. FluxInstance reconciliation continues
after the Helm release completes. Bump the local instance chart version
when changing its template so Terraform plans a Helm upgrade.

## Operator ingress

The workload root also installs the [shared gateways’ discovery chart](../../ingress/README.md#external-traefik-discovery).

Open https://operator.flux.alwaldend.com and sign in with Vault OIDC.
The Flux user group receives the Kubernetes `view` role.

Both gateways terminate TLS and verify the Operator certificate when
connecting to the worker NodePort (30443) over HTTPS. DC1 clients must
trust the Vault server CA. Public clients must present a trusted client
certificate.

### Cut over the Operator URL

1. Apply the [ingress certificate role](../../ingress/approle/README.md)
   and complete the [split DNS checks](../../ingress/README.md#split-dns).
   Verify that both gateways can reach the worker over HTTPS with the
   Operator hostname for TLS verification.
2. Publish the Flux DNS alias. Wait until the DC1 resolver used by Vault
   returns the LAN gateway and public DNS returns the public gateway.
   Allow cached worker answers to expire. Both ACME issuers need port 80
   on their respective gateways for HTTP-01 validation.
3. Deploy the Traefik routes on both gateways. Verify the Vault and
   Let's Encrypt certificates for the Operator hostname. If an earlier
   challenge failed, check DNS and port 80 before reactivating the route
   through Ansible. Confirm issuance before testing login.
4. Update the Vault callback and the UI base URL together. Sign in from
   both views and check that public ingress rejects clients without a
   certificate.

The [Flux AppRole root](../approle/README.md) supplies the Vault OIDC client.
cert-manager uses a short-lived Flux service account token to renew the
backend certificate through Vault. Vault validates the token against the
same Kubernetes endpoint and cluster CA as Helm. Talos uses the endpoint
as both the token issuer and the Kubernetes API audience. Vault verifies the
issuer and uses the API audience for its TokenReview request.

### Replace the Operator ingress resources

The shared Helm fullname helper returns `flux-operator-ingress` for the
configured release because its name contains `operator-ingress`. The
Issuer, ServiceAccount, CA ConfigMap, Role and RoleBinding share this
name. Cluster-wide RBAC names also include the namespace and purpose.

Apply the [AppRole root](../approle/README.md) before the workload root
to update the bound account and issuer audience. Until both changes are
applied, the old issuer cannot renew its certificate. The workload update
replaces the CA ConfigMap before the Operator rolls out its new mount.
Check the Operator rollout and confirm the certificate references the
new issuer before treating the change as complete.

Verify that the `flux-operator-ingress` issuer and `flux-operator-tls` certificate are
ready in `flux-system` after applying the workload root.
