mock_provider "xenorchestra" {}
mock_provider "vault" {}
mock_provider "talos" {
  mock_resource "talos_machine_secrets" {
    defaults = {
      client_configuration = {
        ca_certificate     = "Y2E="
        client_certificate = "Y3J0"
        client_key         = "a2V5"
      }
      machine_secrets = { certs = { k8s = { cert = "Y2E=" } } }
    }
  }
}

variables {
  talos_config_path = "test/flux"
  oidc_client_id    = "test"
  oidc_issuer       = "https://issuer.example.org"
}

run "provision" {
  assert {
    condition = one([for patch in data.talos_machine_configuration.flux["controlplane1"].config_patches : (
      yamldecode(patch).portSelector.protocol == "tcp" &&
      yamldecode(patch).portSelector.ports == [6443] &&
      toset(yamldecode(patch).ingress[*].subnet) == toset([
        "10.10.0.1/32", "192.168.10.67/32", "10.244.0.0/16",
        "${local.nodes.worker1.address}/32",
        "${jsondecode(file("../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
        "${jsondecode(file("../../vault/dns/dnsconfig.json")).records.host1.A.address}/32",
        "${jsondecode(file("../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address}/32",
      ])
    ) if try(yamldecode(patch).name, "") == "kubernetes-api"])
    error_message = "Only existing API clients and the two private gateway addresses may reach TCP 6443."
  }
  assert {
    condition     = length(module.flux) == 2 && local.nodes.controlplane1.machine_type == "controlplane" && local.nodes.worker1.machine_type == "worker"
    error_message = "Provisioning must preserve both Flux node roles."
  }
  assert {
    condition = nonsensitive(toset(keys(jsondecode(local.access_config))) == toset(["talos_ca", "talos_crt", "talos_key", "kubernetes_ca"]) &&
      jsondecode(local.access_config).talos_ca == "Y2E=" &&
      jsondecode(local.access_config).talos_crt == "Y3J0" &&
      jsondecode(local.access_config).talos_key == "a2V5" &&
      jsondecode(local.access_config).kubernetes_ca == "ca"
    )
    error_message = "The write-only Vault payload must contain only the client credentials and Kubernetes CA."
  }
  assert {
    condition = (
      data.talos_machine_configuration.flux["controlplane1"].cluster_name == "flux" &&
      data.talos_machine_configuration.flux["worker1"].cluster_endpoint == "https://flux.alwaldend.com:6443"
    )
    error_message = "The public configuration must preserve the provisioned cluster name and API endpoint."
  }
  command = apply
  override_data {
    target = data.xenorchestra_template.guest
    values = { id = "00000000-0000-4000-8000-000000000001" }
  }
  assert {
    condition     = alltrue([for vm in module.flux : vm.template == data.xenorchestra_template.guest.id])
    error_message = "New nodes must clone the selected template."
  }
}

run "advance_template" {
  command = plan
  override_data {
    target = data.xenorchestra_template.guest
    values = { id = "00000000-0000-4000-8000-000000000002" }
  }
  assert {
    condition     = alltrue([for vm in module.flux : vm.template == "00000000-0000-4000-8000-000000000001"])
    error_message = "Changing the template must preserve both existing VMs."
  }
}

run "replace_worker" {
  command = apply
  plan_options {
    replace = [module.flux["worker1"].xenorchestra_vm.this]
  }
  assert {
    condition     = talos_cluster.flux.id == run.provision.cluster_id
    error_message = "Replacing only the worker must preserve the cluster."
  }
}

run "replace_controlplane" {
  command = apply
  plan_options {
    replace = [module.flux["controlplane1"].xenorchestra_vm.this]
  }
  assert {
    condition     = talos_cluster.flux.id != run.provision.cluster_id
    error_message = "A new control plane must trigger cluster bootstrap."
  }
}
