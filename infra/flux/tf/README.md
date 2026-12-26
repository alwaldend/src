---
title: Flux workloads
---

Terraform installs the Flux Operator using the mirrored Forgejo chart and
image, then applies the FluxInstance after the operator is ready. The instance
uses the distribution embedded in the operator and pulls controller images
from Forgejo. The chart and images support anonymous reads.

The workload root also installs cert-manager with its CRDs and Traefik on
the single Talos node. Both pull their pinned charts
and images from Forgejo. Publish the
[Helm charts](../../../third_party/README.md#mirror-release-artifacts) and
[OCI images](../../images/README.md#oci-images) separately before applying
the workload root. The image inventories also supply the Flux CLI version
used to select the controller distribution.

Complete [cluster setup](../tf_setup/README.md) and verify that
`controlplane1` is Ready and schedulable. Run the workload targets from
dev1. Helm uses the CA from the Flux AppRole's Talos KV record and a
Vault OIDC ID token for `https://flux.alwaldend.com:6443`.

```sh
bazel run //infra/flux/tf:tf.plan
bazel run //infra/flux/tf:tf.apply
```

The pinned cert-manager and Flux Operator charts render CRDs in their
templates. Each controller release must register its APIs before Helm can
install the dependent `Issuer` or `FluxInstance` on a fresh cluster. The
Operator also mounts the Vault CA ConfigMap from the ingress release.
Terraform orders these releases. FluxInstance reconciliation continues
after the Helm release completes. Bump the local instance chart version
when changing its template so Terraform plans a Helm upgrade.

## Operator ingress

The workload root also installs the [public gateway’s discovery chart](../../ingress/README.md#external-traefik-discovery).

Open https://operator.flux.alwaldend.com and sign in with Vault OIDC.
The Flux user group receives the Kubernetes `view` role.

Public Traefik verifies the cluster's certificate against the Operator
hostname over HTTPS on NodePort 30443. All browsers, including DC1 clients,
must present a trusted client certificate to the public gateway.

### Cut over the Operator URL

1. Check that the public gateway can reach the control plane over WireGuard and
   verify its TLS certificate using the Operator hostname.
2. Publish the Operator alias. Check that both DNS views resolve the
   ingress name to the public address. Keep TCP 80 reachable for HTTP-01.
3. Deploy the public route. Verify the Let's Encrypt certificate and
   check that connections without a client certificate fail.
4. Keep the Vault callback and UI base URL in sync. Test login from
   both views.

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
