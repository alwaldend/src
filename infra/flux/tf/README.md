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

From the DC1 LAN, open `https://operator.flux.alwaldend.com:30443` and sign in
with Vault OIDC. DC1 DNS points this name to `worker1`, where the Traefik
Service exposes TCP `30443`. Browsers need to trust the Vault server CA.
The Flux user group receives the Kubernetes `view` role.

The [Flux AppRole root](../approle/README.md) supplies the Vault OIDC client.
cert-manager uses a short-lived Flux service account token to renew the
backend certificate through Vault. Vault validates the token against the
same Kubernetes endpoint and cluster CA as Helm. Talos uses the endpoint
as both the token issuer and the Kubernetes API audience. Vault verifies the
issuer and uses the API audience for its TokenReview request.
Verify that the `flux-operator` issuer and `flux-operator-tls` certificate are
ready in `flux-system` after applying the workload root.
