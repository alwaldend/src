mock_provider "helm" {}

run "https_load_balancer" {
  command = plan

  variables {
    namespace        = "private-ingress"
    helm_repository  = "https://mirror.example.org/helm"
    load_balancer_ip = "192.0.2.15"
    image = {
      registry   = "registry.example.org"
      repository = "team/traefik"
      tag        = "v3"
      digest     = "sha256:${sha256("traefik")}"
    }
  }

  assert {
    condition = (
      helm_release.traefik.name == "traefik" &&
      helm_release.traefik.namespace == "private-ingress" &&
      helm_release.traefik.create_namespace && helm_release.traefik.wait &&
      helm_release.traefik.repository == var.helm_repository &&
      helm_release.traefik.chart == "traefik" &&
      helm_release.traefik.version == one(jsondecode(file("../../../third_party/io_traefik_traefik/artifacts.json")).charts).version
    )
    error_message = "Install the pinned Traefik chart in its ordinary namespace and wait for address allocation."
  }

  assert {
    condition = yamldecode(one(helm_release.traefik.values)) == {
      image = {
        registry   = "registry.example.org"
        repository = "team/traefik"
        tag        = "v3@sha256:${sha256("traefik")}"
      }
      ports = { web = null }
      service = {
        annotations = { "metallb.io/loadBalancerIPs" = "192.0.2.15" }
        spec = {
          type                          = "LoadBalancer"
          allocateLoadBalancerNodePorts = false
          externalTrafficPolicy         = "Cluster"
        }
      }
    }
    error_message = "Serve HTTPS on the requested MetalLB address without host ports or NodePorts."
  }
}
