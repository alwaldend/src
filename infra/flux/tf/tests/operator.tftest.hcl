# Run the local renderer, but never send Kubernetes requests.
provider "kustomization" {
  alias                = "offline"
  kubeconfig_incluster = false
}

override_resource {
  target = kustomization_resource.prerequisites
}

override_resource {
  target = kustomization_resource.operator
}

run "bootstrap_operator" {
  command = plan

  providers = {
    kustomization = kustomization.offline
  }

  variables {
    kubernetes_ca    = "unused"
    kubernetes_token = "unused"
  }

  assert {
    condition = (
      local.endpoint == "https://flux.alwaldend.com:6443" &&
      toset([for obj in kustomization_resource.prerequisites : jsondecode(obj.manifest).metadata.name]) == toset([
        "flux-system",
        "fluxinstances.fluxcd.controlplane.io",
        "fluxreports.fluxcd.controlplane.io",
        "resourcesets.fluxcd.controlplane.io",
        "resourcesetinputproviders.fluxcd.controlplane.io",
      ])
    )
    error_message = "Bootstrap the Flux namespace and operator CRDs on the Flux cluster first."
  }

  assert {
    condition = (
      setunion(toset(keys(kustomization_resource.prerequisites)), toset(keys(kustomization_resource.operator))) == data.kustomization_build.operator.ids &&
      toset([for obj in kustomization_resource.operator : jsondecode(obj.manifest).kind]) == toset([
        "ServiceAccount", "ClusterRole", "ClusterRoleBinding", "Service", "Deployment",
      ])
    )
    error_message = "Manage the complete operator overlay without adding cluster sync or other workloads."
  }

  assert {
    condition = one([
      for obj in kustomization_resource.operator : (
        obj.wait && jsondecode(obj.manifest).metadata.namespace == "flux-system" &&
        startswith(jsondecode(obj.manifest).spec.template.spec.containers[0].image, "forgejo.alwaldend.com/alwaldend/flux-operator@sha256:")
      ) if jsondecode(obj.manifest).kind == "Deployment"
    ])
    error_message = "Wait for the operator Deployment using the pinned Forgejo image."
  }
}
