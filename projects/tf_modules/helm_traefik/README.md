---
title: Traefik Helm module
description: Install Traefik with an HTTPS LoadBalancer Service
---

`helm_traefik` installs the [mirrored Traefik chart](../../../third_party/io_traefik_traefik/README.md)
in an ordinary namespace. It requests `load_balancer_ip` from MetalLB
and exposes HTTPS on TCP 443 without host ports or NodePort allocation.
The caller owns Ingress resources and TLS certificates.

Configure the Helm provider in the calling root and pass `helm_repository`
and an `image` with the mirror registry, repository, tag and digest.
The namespace defaults to `traefik`. Permit it in the
[MetalLB pool](../helm_metallb/README.md) and wait for that pool before
installing Traefik, as in [Flux](../../../infra/flux/tf/README.md#metallb-and-traefik).
The `service` output reports the release namespace and requested address.

Include `//projects/tf_modules/helm_traefik` in the root's runtime and test
data alongside its image inventory. The module package includes the pinned
chart metadata.
