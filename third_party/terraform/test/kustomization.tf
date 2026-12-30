terraform {
  required_providers {
    kustomization = {
      source = "kbst/kustomization"
    }
  }
}

provider "kustomization" {
  # Rendering local files requires no cluster credentials.
  kubeconfig_incluster = false
}

data "kustomization_build" "fixture" {
  path = path.module
}
