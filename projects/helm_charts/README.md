---
title: Helm charts
description: Shared Helm templates for release names and Kubernetes labels
statuses:
  - active
languages:
  - yaml
tags:
  - helm
  - k8s
---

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
  - name: projects-helm-charts-charts-default
    version: 0.2.0
```

Package the output of `//projects/helm_charts:default` under
`charts/default.tgz` inside the consumer. Helm loads the templates
offline without a separate installation. The library creates no resources.

```yaml
metadata:
  name: {{ include "alwaldend.v1.fullname" . }}
  labels:
    {{- include "alwaldend.v1.labels" . | nindent 4 }}
```

Keep permissions in the component that needs them. For example, ingress
owns the rules its Traefik gateways use for Kubernetes discovery.
