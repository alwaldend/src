---
title: Flux cluster
description: Single-node Talos cluster, Flux bootstrap and Git sync
tags:
  - flux
  - dns
  - vault
---

This project provisions a single schedulable Talos control plane on XCP-ng
and bootstraps Flux from [one local Kustomization](bootstrap/kustomization.yaml). Cluster setup
and Flux bootstrap have independent lifecycles.

[![Flux bootstrap, Git reconciliation, Vault integration and HTTPS access to the Operator](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Provisioning

Each Terraform root has separate state.

1. [AppRole](approle/README.md) manages Vault identities, policies, PKI and OIDC.
2. [DNS](dns/README.md) manages the API and node names and reserves ingress addresses.
3. [Cluster setup](tf_setup/README.md) provisions the VM and Kubernetes API,
   configures administrator access and publishes issuer metadata in Vault.
4. [Flux bootstrap](tf/README.md) installs the operator and the public server
   CA, then applies the FluxInstance to start Git sync.

## Operator network access

[Flux Operator](https://operator.flux.alwaldend.com) uses Vault login on
both paths. DC1 clients reach [Traefik](#traefik) directly. The
[public gateway](../ingress/README.md#split-dns) also requires a client
certificate and forwards HTTPS over WireGuard to the same ingress.
The private Kubernetes API remains at `https://flux.alwaldend.com:6443`.

The [bootstrap patch](bootstrap/operator-web.yaml) configures the Operator
to trust Vault and watch the web Secret. The controller starts Git sync
even on a fresh cluster. The web listener waits for its first valid
configuration. The [viewer binding](kustomization/operator-ingress/rbac.yaml)
grants `flux-ui:src_infra_flux_users` the cluster-wide `view` role.

[Platform sync](sync/operator-ingress.yaml) waits for Traefik, the Vault
issuer and the OIDC credentials. The [Ingress](kustomization/operator-ingress/ingress.yaml)
terminates TLS at Traefik. A [dedicated Service](kustomization/operator-ingress/service.yaml)
selects only pods configured to watch the Secret. Traefik connects to the
Operator over HTTP on port 9080. The [NetworkPolicy](kustomization/operator-ingress/network-policy.yaml)
allows that traffic from Traefik pods. Flannel alone does not enforce it.

On an existing cluster, apply the [bootstrap root](tf/README.md#deploy)
to update the Deployment. If Git sync runs first, the new Service has no
endpoints until the rollout. Verify the following after both steps.

1. The `operator-ingress` Kustomization and `flux-operator` Certificate
   report `Ready=True` and the `flux-operator-web` Service has an endpoint.
2. From DC1, verify the certificate and Vault login in a fresh session.
   A member of the Flux users group should see resources without write access.
3. From outside DC1, verify the gateway rejects clients without a certificate
   and offers the same Vault login to authorized clients.

```sh
bazel test //infra/flux/tf:operator_test //infra/flux/sync:operator_ingress_test
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/operator-ingress"
```

## External Secrets

The [platform sync](sync/external-secrets.yaml) installs External Secrets
and waits for the controllers before reconciling `operator-oidc`. The
[Flux overlay](kustomization/external-secrets/kustomization.yaml) limits
the controller to `flux-system`. It can manage Secrets there and request
tokens for `flux-operator-oidc`. Only platform administrators should be
able to change resources in either `external-secrets` or `flux-system`.

The [Vault generator](kustomization/external-secrets/operator/vault.yaml)
uses a short-lived service account token to log in to `flux-kubernetes`.
Vault uses the same token for Kubernetes TokenReview. The existing public
CA ConfigMap authenticates Vault. The generator reads the OIDC client
from the Vault Identity API, which avoids copying credentials into KV.

The [ExternalSecret](kustomization/external-secrets/operator/credentials.yaml)
refreshes the `config.yaml` key of `flux-operator-web` hourly. It includes
the client ID and secret and prefixes UI identities with `flux-ui:`.
The Operator reloads changes to the Secret without a pod restart.

Apply the [client read role](approle/README.md#operator-credentials) before
merging the registration. Without the role, the credential sync will retry
Vault login. Neither the Flux bootstrap nor the Git repository needs the
client secret. Check both Flux Kustomizations and the `flux-operator-web`
ExternalSecret for `Ready=True` without printing Secret contents.

```sh
bazel test //infra/flux/sync:external_secrets_test //infra/flux/approle:all
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/external-secrets"
```

## Git sync

The [FluxInstance](bootstrap/instance.yaml)
asks the operator to create the `flux-system` GitRepository and Kustomization
in `flux-system`. They follow `master` on Forgejo and reconcile
[infra/flux/sync](sync/kustomization.yaml). Merging changes there activates
the registered workloads without another Terraform apply.

Keep that directory under platform control. Register remote workloads there using a Flux Kustomization
with an explicit target cluster and a path to the workload overlay under
`infra/<project>/kustomization/`. Never include a remote workload's manifests
directly in the hub's resource list.

### Deployment accounts

Platform Git sync builds the [deployer overlays](sync/deployers/kustomization.yaml)
on the hub. Each overlay imports the [shared base](sync/deployers/base/kustomization.yaml)
and sets `namespace` and `namePrefix`. The [Harbor overlay](sync/deployers/harbor/kustomization.yaml)
creates the `harbor` namespace and `harbor-deployer` ServiceAccount.
Automatic token mounting is disabled. The base grants no hub permissions.

[Harbor](../harbor/tf_setup/README.md#flux-access) trusts
`harbor/harbor-deployer` as a cluster administrator. Restrict changes to
the list, pod creation and token requests in these namespaces to platform
administrators. Revoke the target's trust before removing a name. The
Kustomize controller prunes the account and retains its namespace.

For a new cluster, copy the Harbor overlay directory, set the namespace to
the cluster name and use that name followed by a hyphen as the prefix.
The offline test rejects names longer than 54 characters, `flux-system`,
`default` and names starting with `kube-`.
Add the directory name to the parent's `resources` list and its `:manifests`
target to the [Bazel inputs](sync/deployers/BUILD.bazel).
[Cluster setup](tf_setup/README.md#service-account-discovery) reads the same
list for the API allowlist. Verify discovery and the deployer's permissions
before registering a remote workload.

```sh
bazel test //infra/flux/sync:deployers_test
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/sync/deployers"
```

## MetalLB

The [platform sync](sync/metallb.yaml) reconciles two local Flux
Kustomizations in `flux-system` using the existing GitRepository.

1. `metallb` installs the [native controller and speaker](kustomization/metallb/kustomization.yaml)
   and waits for readiness. Only the single-node overlay bypasses the control
   plane's load-balancer exclusion label and disables memberlist gossip.
   The speaker requires host networking and `NET_RAW`. Restrict access to
   the privileged `metallb-system` namespace to platform administrators.
2. `metallb-config` waits for `metallb` so the CRDs and admission webhook
   are available before it creates the [ingress pool and Layer 2 advertisement](kustomization/metallb/config/ingress.yaml).

The pool contains the single address reserved for `ingress.flux.alwaldend.com`
in [DC1 DNS](dns/dnsconfig.json). Only a LoadBalancer Service in `traefik`
that explicitly requests the address or the `ingress` pool can claim it.
The Traefik Service requests the pool. Restore peer discovery and revisit the exclusion
label before adding more nodes.

Verify the Git paths, dependencies, mirrored images and DNS reservation offline.

```sh
bazel test //infra/flux/sync:metallb_test //third_party/io_metallb_metallb:update_tests
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/metallb"
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/metallb/config"
```

After merge, confirm both Flux Kustomizations report `Ready=True` at the
expected revision. Check the controller Deployment, speaker DaemonSet and
`ingress` IPAddressPool and L2Advertisement in `metallb-system`.

## cert-manager

The [platform sync](sync/cert-manager.yaml) installs certificate management
on the Flux cluster in two stages.

1. `cert-manager` installs the [controllers and webhook](kustomization/cert-manager/kustomization.yaml)
   and waits for readiness. The controller trusts the public server CA
   alongside the system roots. Restart the controller after rotating that CA.
2. `cert-manager-issuer` creates the [operator Issuer](kustomization/cert-manager/issuer/issuer.yaml)
   and [permissions](kustomization/cert-manager/issuer/rbac.yaml) in the Flux cluster.
   The issuer is scoped to `flux-system`. The controller requests a short-lived
   token for `flux-operator-ingress`. Vault uses that token for Kubernetes
   TokenReview and grants access to the operator signing path.

The [AppRole root](approle/operator_issuer.tf) restricts signing to
`operator.flux.alwaldend.com` for up to seven days. [Cluster setup](tf_setup/README.md#vault-token-review)
supplies Vault with the Kubernetes API endpoint and CA. No static Vault token
is needed. The [Operator Certificate](kustomization/operator-ingress/certificate.yaml)
requests that hostname for seven days.

```sh
bazel test //infra/flux/sync:cert_manager_test //infra/flux/tf_setup:all
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/cert-manager"
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/cert-manager/issuer"
```

After merge, check both Flux Kustomizations at the merged revision, the
three Deployments in `cert-manager` and the `flux-operator-ingress` Issuer's
`Ready` condition in `flux-system`.

## Traefik

The [local Flux Kustomization](sync/traefik.yaml) waits for
`metallb-config` and then installs the [ingress controller](kustomization/traefik/kustomization.yaml).
The `traefik/traefik` LoadBalancer Service requests the `ingress` pool.
It forwards TCP 443 on `ingress.flux.alwaldend.com` to Traefik on port 8443. The controller runs without root privileges, host ports or NodePorts.

Traefik watches `traefik` for its published Service and `flux-system`
for the Operator route. Its [discovery permissions](../../projects/kustomization/traefik/rbac.yaml)
include reading all Secrets in both namespaces. Keep these namespaces under
platform control. Use `spec.ingressClassName: traefik` and a namespaced TLS
Secret for application routes. The controller installation creates no
Ingress or Certificate.

```sh
bazel test //infra/flux/sync:traefik_test //infra/flux/sync:metallb_test
bazel run //tools/kubectl -- kustomize "$PWD/infra/flux/kustomization/traefik"
```

After merge, confirm the `traefik` Flux Kustomization and Deployment are
ready. Check that the Service has the reserved IP and no allocated NodePort.
Until a route supplies a certificate, expect Traefik's default certificate
and an HTTP 404 for an unmatched HTTPS request.

## Diagrams

- [Cluster architecture](docs/architecture.mmd)
- [Operator network access](docs/network-access.mmd)
- [Historical deployment proposal](docs/project-deployments.mmd)
