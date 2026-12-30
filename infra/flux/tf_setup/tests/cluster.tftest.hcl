# Generate the real Talos configuration locally. Intercept every remote operation.
mock_provider "xenorchestra" {}
mock_provider "vault" {}

override_resource {
  target = module.cluster.talos_cluster.this
}

override_resource {
  target = module.cluster.talos_machine_configuration_apply.node
}

variables {
  talos_config_path = "test/flux"
  oidc_client_id    = "test-flux"
  oidc_issuer       = "https://vault.example.org/v1/identity/oidc/provider/flux"
}

run "bootstrap" {
  command = apply
  assert {
    condition = (
      keys(module.cluster.vm_ids) == ["controlplane1"] &&
      local.node.cpus == 2 && local.node.memory_min_gib == 2 && local.node.memory_gib == 4 &&
      local.node.machine_type == "controlplane" &&
      local.node.address == "192.168.10.60" &&
      local.endpoint == "https://flux.alwaldend.com:6443" &&
      local.node.address == local.records.ha1.A.address
    )
    error_message = "Provision the Flux control plane with two vCPUs and a 2–4 GiB memory range at the API address."
  }

  assert {
    condition = (
      toset(local.kubernetes_api.allowed_subnets) == toset([
        "192.168.10.51/32", "192.168.10.60/32", "10.244.0.0/16", "10.10.0.1/32",
        "${jsondecode(file("../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
        "${jsondecode(file("../../vault/dns/dnsconfig.json")).records.host1.A.address}/32",
        "${jsondecode(file("../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address}/32",
      ])
    )
    error_message = "Restrict the API to the node, pods, deployment host, Harbor node, Vault, metrics and the public gateway's WireGuard address."
  }

  assert {
    condition = (
      local.kubernetes_api.vault_oidc == { issuer = var.oidc_issuer, audience = var.oidc_client_id } &&
      yamldecode(yamldecode(file("config/administrators.yaml")).manifest).roleRef.name == "cluster-admin" &&
      one(yamldecode(yamldecode(file("config/administrators.yaml")).manifest).subjects).name == "vault:src_infra_flux_admins"
    )
    error_message = "Trust only the configured Vault issuer and bind its Flux administrators to cluster-admin."
  }

  assert {
    condition     = module.cluster.flux_username == null && local.kubernetes_api.issuer_discovery
    error_message = "Flux must expose discovery without trusting its own issuer as an external identity provider."
  }
  assert {
    condition = (
      vault_kubernetes_auth_backend_config.operator_issuer.backend == jsondecode(file("../operator-issuer.json")).vaultAuth &&
      vault_kubernetes_auth_backend_config.operator_issuer.kubernetes_host == local.endpoint &&
      vault_kubernetes_auth_backend_config.operator_issuer.kubernetes_ca_cert == module.cluster.kubernetes_ca &&
      vault_kubernetes_auth_backend_config.operator_issuer.issuer == local.endpoint &&
      vault_kubernetes_auth_backend_config.operator_issuer.disable_local_ca_jwt &&
      vault_kubernetes_auth_backend_config.operator_issuer.token_reviewer_jwt == null
    )
    error_message = "Use the Flux cluster API and CA for Vault TokenReview without a static reviewer JWT."
  }
  assert {
    condition = (
      vault_kv_secret_v2.flux_issuer.name != var.talos_config_path &&
      jsondecode(vault_kv_secret_v2.flux_issuer.data_json) == {
        issuer        = local.endpoint
        address       = local.node.address
        kubernetes_ca = module.cluster.kubernetes_ca
      } &&
      startswith(module.cluster.kubernetes_ca, "-----BEGIN CERTIFICATE-----")
    )
    error_message = "Publish only Flux's public issuer details outside its Talos credentials."
  }
}
