---
title: Flux workloads
---

Terraform installs the Flux Operator using the mirrored Forgejo chart and
image, then applies the FluxInstance after the operator is ready. The instance
uses the distribution embedded in the operator and pulls controller images
from Forgejo. The chart and images support anonymous reads.

The workload root also installs cert-manager, MetalLB and Traefik on the
single Talos node. Publish the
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

## Git sync

Merge the [platform sync root](../README.md#git-sync) into Forgejo
`master` before upgrading the FluxInstance. The workload root passes the
public server CA to the instance chart. Its `flux-instance-forgejo-ca`
Secret contains only `ca.crt`. Forgejo allows anonymous Git reads.

After rollout, check the `flux-system` GitRepository and Kustomization in
the `flux-system` namespace. Both should report `Ready=True`. Compare the
source's `status.artifact.revision` with the Kustomization's
`status.lastAppliedRevision` and the expected commit on `master`.
The initial resource list installs no workloads.

## Remote deployment identities

The [target list](../deployment-targets.json) adds the registered control
planes to the API firewall. While this list is nonempty, the chart grants
anonymous reads of the two [discovery endpoints](../tf_setup/README.md#service-account-discovery). The FluxInstance release
creates one namespace and one ServiceAccount per target on the Flux cluster.
For Harbor the subject is `system:serviceaccount:harbor:harbor-deployer`.
The account has token automount disabled and receives no local role bindings.
Only platform administrators should have write access to this namespace.
Helm keeps the namespace on removal to preserve any other resources in it.

The FluxInstance enables `ObjectLevelWorkloadIdentity` on helm-controller
so it can request a token for the account named by the remote connection
ConfigMap. The receiving cluster controls authorization separately.

## MetalLB and Traefik

The DC1 A record for `ingress.flux.alwaldend.com` in the
[Flux DNS inventory](../dns/README.md) supplies the address for the
MetalLB pool, Traefik Service and public gateway. Before deploying, confirm
that the address is unused on the LAN and outside DHCP. DNS alone cannot
reserve an address on the network.

The [MetalLB module](../../../projects/tf_modules/helm_metallb/README.md)
owns the first three releases. The
[Traefik module](../../../projects/tf_modules/helm_traefik/README.md)
waits for the pool before requesting the ingress address. Flux supplies
the Helm provider, mirrored image pins, single-node setting and DC1 address.

1. `metallb-namespace` stores its release in `kube-system`. The
   [privileged namespace chart](../../../projects/helm_charts/README.md#privileged-namespace)
   creates `metallb-system` for MetalLB's host-networked speaker. Keep
   writes restricted to administrators. Helm retains this namespace on
   uninstall and requires matching ownership for an existing namespace.
2. `metallb` installs the [mirrored chart](../../../third_party/io_metallb_metallb/README.md)
   and CRDs. The controller and speaker use digest-pinned Forgejo images
   with both FRR modes disabled.
3. `ingress` installs the [layer 2 chart](../../../projects/helm_charts/README.md#metallb-layer-2).
   Its `IPAddressPool` contains one `/32` with automatic allocation disabled.
   Only the `traefik` namespace can request it. The `L2Advertisement`
   selects only that pool.
4. `traefik` runs a non-root Deployment under normal Pod Security.
   Its LoadBalancer Service explicitly requests the address and forwards
   TCP 443 to HTTPS on 8443. NodePort allocation is disabled.

The single Talos control plane carries the load balancer exclusion label.
This cluster sets [`speaker.ignoreExcludeLB`](https://metallb.io/troubleshooting/#metallb-is-not-advertising-my-service-from-my-control-plane-nodes-or-from-my-single-node-cluster)
so the speaker can announce the IP via ARP. Speaker gossip is disabled
on this one node. Revisit node selection and memberlist before adding nodes.
The address is unavailable while the VM is down.

## Operator ingress

The workload root also installs the [public gateway’s discovery chart](../../ingress/README.md#external-traefik-discovery).

Open https://operator.flux.alwaldend.com and sign in with Vault OIDC.
The Flux user group receives the Kubernetes `view` role.

In DC1 the Operator CNAME points to `ingress.flux.alwaldend.com`.
Browsers connect directly to cluster Traefik on TCP 443 and validate
the Vault-issued server certificate for `operator.flux.alwaldend.com`.
Cluster Traefik does not require a browser client certificate.

Globally the alias points to `ingress.alwaldend.com`. Public Traefik
requires a trusted client certificate and verifies the cluster's server
certificate against the Operator hostname over WireGuard.

### Cut over the Operator URL

On a fresh installation the DNS root already published the Operator
aliases alongside the API name. The UI remains unavailable until the
workloads and TLS certificate are ready. When upgrading with working API
DNS, the workload root reads the new address from the repository, so
you can test it before publishing the DC1 alias.

1. Confirm that the Traefik Service has the expected address and MetalLB
   reports a layer 2 announcement. Verify HTTPS from the public gateway over
   WireGuard using that address and the Operator hostname for TLS. For an
   upgrade, check that the Service has no remaining NodePort allocation.
2. From DC1, override the Operator hostname locally to the MetalLB address
   for a test request. Verify HTTPS with the Vault CA and no client
   certificate.
3. On upgrade, apply the DNS root now. Verify both DNS answers. Deploy
   the public route and keep public TCP 80 reachable for HTTP-01. Verify
   the Let's Encrypt certificate and check that public connections
   without a client certificate fail.
4. Test Vault login from each view. Both must return to
   `https://operator.flux.alwaldend.com/oauth2/callback`.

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
