mock_provider "helm" {}

variables {
  helm_repository = "https://mirror.example.org/helm"
  images = [
    { repository = "quay.io/metallb/speaker", tag = "v2", digest = "sha256:${sha256("speaker")}" },
    { repository = "quay.io/metallb/controller", tag = "v1", digest = "sha256:${sha256("controller")}" },
  ]
  addresses  = ["192.0.2.20/32", "192.0.2.30-192.0.2.39"]
  namespaces = ["web", "private"]
}

run "layer_two" {
  command = plan

  assert {
    condition = (
      helm_release.namespace.name == "metallb-namespace" &&
      helm_release.namespace.namespace == "kube-system" &&
      !helm_release.namespace.take_ownership &&
      endswith(helm_release.namespace.chart, "/privileged-namespace.tgz") &&
      fileexists(helm_release.namespace.chart) &&
      yamldecode(one(helm_release.namespace.values)).fullnameOverride == "metallb-system" &&
      helm_release.metallb.namespace == "metallb-system" &&
      helm_release.metallb.name == "metallb" &&
      helm_release.metallb.chart == "metallb" &&
      helm_release.metallb.repository == var.helm_repository &&
      helm_release.metallb.version == one(jsondecode(file("../../../third_party/io_metallb_metallb/artifacts.json")).charts).version &&
      helm_release.metallb.wait && !helm_release.metallb.skip_crds
    )
    error_message = "Prepare the dedicated MetalLB namespace and install the mirrored chart and CRDs."
  }

  assert {
    condition = (
      !yamldecode(helm_release.metallb.values[0]).frrk8s.enabled &&
      !yamldecode(helm_release.metallb.values[0]).speaker.frr.enabled &&
      !yamldecode(helm_release.metallb.values[1]).speaker.ignoreExcludeLB &&
      yamldecode(helm_release.metallb.values[1]).speaker.memberlist.enabled &&
      alltrue([for image in var.images :
        yamldecode(helm_release.metallb.values[0])[basename(image.repository)].image.repository == "forgejo.alwaldend.com/alwaldend/${basename(image.repository)}" &&
        yamldecode(helm_release.metallb.values[1])[basename(image.repository)].image.tag == "${image.tag}@${image.digest}"
      ])
    )
    error_message = "Use pinned layer 2 images and respect node exclusions with speaker gossip by default."
  }

  assert {
    condition = (
      helm_release.pool.name == "ingress" &&
      helm_release.pool.namespace == helm_release.metallb.namespace &&
      endswith(helm_release.pool.chart, "/metallb-l2.tgz") &&
      fileexists(helm_release.pool.chart) &&
      yamldecode(one(helm_release.pool.values)) == {
        addresses  = ["192.0.2.20/32", "192.0.2.30-192.0.2.39"]
        namespaces = ["web", "private"]
      }
    )
    error_message = "Limit the layer 2 pool to the requested addresses and namespaces."
  }
}

run "single_control_plane" {
  command = plan

  variables {
    single_node = true
    addresses   = ["192.0.2.15/32"]
    namespaces  = ["traefik"]
  }

  assert {
    condition = (
      yamldecode(helm_release.metallb.values[1]).speaker.ignoreExcludeLB &&
      !yamldecode(helm_release.metallb.values[1]).speaker.memberlist.enabled &&
      yamldecode(one(helm_release.pool.values)) == {
        addresses  = ["192.0.2.15/32"]
        namespaces = ["traefik"]
      }
    )
    error_message = "Announce a dedicated address on the only control plane without speaker gossip."
  }
}
