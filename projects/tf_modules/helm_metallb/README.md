---
title: MetalLB Helm module
description: Install MetalLB and a namespace-restricted layer 2 address pool
---

`helm_metallb` installs the privileged `metallb-system` namespace, the
[mirrored MetalLB chart](../../../third_party/io_metallb_metallb/README.md)
and the [layer 2 pool](../../helm_charts/README.md#metallb-layer-2), in
that order. Use it once per cluster. Configure the Helm provider in the
calling root. See the [Flux installation](../../../infra/flux/tf/README.md#metallb-and-traefik).

Supply `helm_repository` and the controller and speaker `images` from the
MetalLB image inventory. The module pins both image tags and digests.
It uses the Forgejo image repositories from the mirrored values and
disables both FRR modes.

Reserve the CIDRs or ranges in `addresses` outside DHCP. Only Services
in `namespaces` can request these addresses and allocation is opt-in.
On a multi-node cluster, leave `single_node` at its default of `false`.
On a lone excluded control plane, set it to `true` so the speaker can
advertise the pool without peer discovery.
The `pool` output exposes the configured addresses and eligible namespaces.

Include `//projects/tf_modules/helm_metallb` in the root's runtime and test
data alongside its image inventory. The module package includes the local
charts, their versions and the upstream chart inputs.
