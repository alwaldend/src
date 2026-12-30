---
title: Helm charts
description: Shared Helm helpers, privileged namespaces and MetalLB layer 2 address pools
statuses:
  - active
languages:
  - yaml
tags:
  - helm
  - k8s
---

All first-party Helm chart names start with `alwaldend-`. Component charts
include their owner and chart basename. For example,
`infra/ingress/charts/traefik-discovery` becomes `alwaldend-infra-ingress-traefik-discovery`.
Omit internal directories unless needed to distinguish charts.

Shared charts in `projects/helm_charts/charts/<chart>` use the Helm name
`alwaldend-<chart>`. The default library is `alwaldend-default`.

Build and test the helper library without a Kubernetes cluster.

```sh
bazel build //projects/helm_charts:default
bazel test //projects/helm_charts:render_test
```

## Default helpers

Pass the consuming chart's root context to each helper. The library uses
the naming conventions from `helm create`.

- `alwaldend.v1.name` uses the chart name or `nameOverride`.
- `alwaldend.v1.fullname` combines release and chart names unless the release
  already contains the chart name. Set `fullnameOverride` to choose an exact name.
- `alwaldend.v1.chart` formats the chart name and version for a label.
- `alwaldend.v1.selectorLabels` identifies the application and release.
- `alwaldend.v1.labels` adds chart metadata, the optional application version
  and the release manager to the selector labels.
- `alwaldend.v1.serviceAccountName` honors `serviceAccount.name`. Otherwise it
  uses the full name when `serviceAccount.create` is true and `default` when
  creation is disabled or the configuration is absent.

Name and chart helpers truncate to 63 characters and trim a trailing hyphen.
For a release named `prod` of chart `worker`, the full name is `prod-worker`.

## Use the library

Declare the library in the consuming chart's `Chart.yaml`.

```yaml
dependencies:
  - name: alwaldend-default
    version: 0.3.0
```

Pass the library target to the [Helm packaging macro](../../tools/helm/README.md).
For example, the Traefik discovery chart uses the following declaration.

```starlark
load("//tools/helm/rules:al_helm_chart.bzl", "al_helm_chart_package")

al_helm_chart_package(
    name = "discovery_archive",
    chart_dir = "charts/traefik-discovery",
    chart_name = "alwaldend-infra-ingress-traefik-discovery",
    deps = ["//projects/helm_charts:default"],
)
```

The resulting `traefik-discovery.tgz` bundles the library as
`charts/default.tgz` under the chart root. Helm loads the templates
offline without a separate installation. The library creates no resources.

```yaml
metadata:
  name: {{ include "alwaldend.v1.fullname" . }}
  labels:
    {{- include "alwaldend.v1.labels" . | nindent 4 }}
```

Keep permissions in the component that needs them. For example, ingress
owns the rules its Traefik gateways use for Kubernetes discovery.

## Privileged namespace

Use `alwaldend-privileged-namespace` to prepare a dedicated namespace for
workloads that need a Pod Security exception. The chart creates one
Namespace with `pod-security.kubernetes.io/enforce: privileged`. It leaves
audit and warning defaults unchanged.

Store the release in an existing administrative namespace. Set
`fullnameOverride` to the exact workload namespace. The chart rejects
`default`, names starting with `kube-` and the release namespace.

```sh
bazel test //projects/helm_charts:privileged_namespace_test
bazel build //projects/helm_charts:privileged_namespace
bazel run //tools/helm -- template metallb-namespace \
  "$PWD/bazel-bin/projects/helm_charts/privileged-namespace.tgz" \
  --namespace kube-system --set-string fullnameOverride=metallb-system
```

Install the workload after this release, with namespace creation disabled.
Use one release per namespace. Helm requires matching ownership metadata
for an existing namespace. Plan any migration before installation.

The [Helm keep policy](https://helm.sh/docs/howto/charts_tips_and_tricks/#tell-helm-not-to-uninstall-a-resource)
retains the namespace and its contents on uninstall. The privileged label
also remains. Restrict writes to trusted administrators throughout its
lifetime and review remaining resources before retiring it.

## MetalLB layer 2

Install `alwaldend-metallb-l2` in the same namespace as
[MetalLB](../../third_party/io_metallb_metallb/README.md) once its custom
resource definitions and admission webhook are ready. Each release creates
an `IPAddressPool` and an `L2Advertisement` that selects only that pool.

Set `addresses` to reserved CIDRs or address ranges on the speakers' LAN.
Set `namespaces` to the workload namespaces eligible to request those
addresses. Both lists are required. The example uses a documentation address.

```sh
bazel test //projects/helm_charts:metallb_l2_test
bazel build //projects/helm_charts:metallb_l2
bazel run //tools/helm -- template lan \
  "$PWD/bazel-bin/projects/helm_charts/metallb-l2.tgz" \
  --namespace metallb-system \
  --set-json 'addresses=["192.0.2.50/32"]' --set-json 'namespaces=["traefik"]'
```

The pool disables automatic assignment. A `LoadBalancer` Service in an
eligible namespace must explicitly request a pool or address. For example,
the [Traefik module](../tf_modules/helm_traefik/README.md) uses the
`metallb.io/loadBalancerIPs` annotation to request the ingress address.
