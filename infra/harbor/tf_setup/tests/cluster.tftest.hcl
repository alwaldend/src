# Generate the real Talos configuration locally. Intercept every remote operation.
mock_provider "xenorchestra" {}
mock_provider "vault" {
  mock_data "vault_kv_secret_v2" {
    defaults = {
      data = {
        issuer        = "https://flux.example.org:6443"
        address       = "192.0.2.60"
        kubernetes_ca = "test-flux-ca"
      }
    }
  }
}

override_resource {
  target = module.cluster.talos_cluster.this
}

override_resource {
  target = module.cluster.talos_machine_configuration_apply.node
}

variables {
  talos_config_path = "test/harbor"
  oidc_client_id    = "test-harbor"
  oidc_issuer       = "https://vault.example.org/v1/identity/oidc/provider/harbor"
}

run "bootstrap" {
  command = apply

  assert {
    condition = (
      keys(module.cluster.vm_ids) == ["controlplane1"] &&
      local.node.machine_type == "controlplane" &&
      local.node.hostname == trimsuffix(local.records.api.CNAME.target, ".") &&
      local.node.address == local.records.controlplane1.A.address &&
      local.node.address != local.records.root.A.address &&
      local.endpoint == "https://api.harbor.alwaldend.com:6443" &&
      local.node.cpus == 2 && local.node.memory_min_gib == 2 && local.node.memory_gib == 4
    )
    error_message = "Bootstrap one Harbor control plane at the API alias, separate from the registry."
  }

  assert {
    condition = (
      module.cluster.flux_username == "flux-admin:system:serviceaccount:harbor:harbor-deployer" &&
      toset(local.kubernetes_api.allowed_subnets) == toset([
        "${local.node.address}/32", "10.244.0.0/16",
        "${jsondecode(file("../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
      ])
    )
    error_message = "Use the dedicated Harbor admin identity and preserve the existing API allowlist."
  }

  assert {
    condition = (
      local.kubernetes_api.vault_oidc == { issuer = var.oidc_issuer, audience = var.oidc_client_id } &&
      yamldecode(yamldecode(file("config/administrators.yaml")).manifest).roleRef.name == "cluster-admin" &&
      one(yamldecode(yamldecode(file("config/administrators.yaml")).manifest).subjects).name == "vault:src_infra_harbor_admins"
    )
    error_message = "Preserve the Harbor Vault client and the separate Harbor administrator group binding."
  }
}
