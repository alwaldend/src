---
title: Flux workloads
---

Terraform installs the Flux Operator using the mirrored Forgejo chart and
image, then applies the FluxInstance after the operator is ready. The instance
uses the distribution embedded in the operator and pulls controller images
from Forgejo. The chart and images support anonymous reads.

The workload root also installs cert-manager with its CRDs and Traefik with
a non-root loopback HTTPS listener on the VM. Both pull their pinned charts
and images from Forgejo. Publish the [cert-manager](../../../third_party/io_cert_manager_cert_manager/README.md)
and [Traefik](../../../third_party/io_traefik_traefik/README.md) mirrors before
applying the root.

Apply the [VM setup root](../tf_setup/README.md) to bootstrap Kubernetes
and check API readiness before using this root. Talos installs the cluster
administrator binding for the Flux AppRole's Vault group during bootstrap.
Run the workload targets from dev1, which can reach the private Kubernetes API on TCP 6443.
AL reads the API endpoint and cluster CA published by the VM root to Vault.
Helm connects directly and authenticates with a Vault OIDC ID token.

The control plane retains the default `NoSchedule` taint. The setup root
provisions `worker1` for Flux and cert-manager. Verify that the worker is
Ready before applying the workload root. Traefik still needs an ingress
configuration that satisfies Talos's baseline Pod Security policy, which
rejects the release's current `hostNetwork` setting.

```sh
bazel run //infra/flux/tf:tf.plan
bazel run //infra/flux/tf:tf.apply
```

Helm waits for the operator deployment. FluxInstance reconciliation continues
after the Helm release completes. Bump the local instance chart version
when changing its template so Terraform plans a Helm upgrade.

## Operator ingress

Open `https://operator.flux.alwaldend.com` and sign in with Vault OIDC.
On the DC1 management and workload LANs, DNS points directly to the Flux VM
and browsers need to trust the Vault server CA. Outside those LANs, use
[shared ingress](../../ingress/README.md) with a trusted client certificate.
The Flux user group receives the Kubernetes `view` role.

The [Flux AppRole root](../approle/README.md) supplies the Vault OIDC client.
cert-manager uses a short-lived Flux service account token to renew the
backend certificate through Vault. Vault validates the token against the
same Kubernetes endpoint and cluster CA as Helm. The Traefik release
listens on loopback TCP 8443. Operator access
on the Talos VM needs an ingress listener on TCP 443 that reaches Traefik.

Before applying [shared ingress](../../ingress/README.md), apply the
[Flux DNS root](../dns/README.md) and verify that the `flux-operator` issuer and
`flux-operator-tls` certificate are ready in `flux-system`. Shared ingress
connects to `dc1.operator.flux.alwaldend.com` over WireGuard, with TLS
verification for the public hostname.
