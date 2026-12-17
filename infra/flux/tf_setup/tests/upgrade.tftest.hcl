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
    condition     = length(xenorchestra_vm.flux) == 2 && local.nodes.controlplane1.machine_type == "controlplane" && local.nodes.worker1.machine_type == "worker"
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
    condition     = alltrue([for vm in xenorchestra_vm.flux : vm.template == data.xenorchestra_template.guest.id])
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
    condition     = alltrue([for vm in xenorchestra_vm.flux : vm.template == "00000000-0000-4000-8000-000000000001"])
    error_message = "Changing the template must preserve both existing VMs."
  }
}
