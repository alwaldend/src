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
      local.api_rule.portSelector.protocol == "tcp" &&
      local.api_rule.portSelector.ports == [6443] &&
      toset(local.api_rule.ingress[*].subnet) == toset([
        "${local.node.address}/32", "10.244.0.0/16",
        "${jsondecode(file("../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
        "${jsondecode(file("../../flux/dns/dnsconfig.json")).records.controlplane1.A.address}/32",
      ])
    )
    error_message = "Permit only the Harbor node, its pods, dev1 and the Flux node on the Kubernetes API port."
  }

  assert {
    condition = (
      one(local.authentication.configuration.jwt).issuer.url == var.oidc_issuer &&
      one(one(local.authentication.configuration.jwt).issuer.audiences) == var.oidc_client_id &&
      one(local.authentication.configuration.jwt).issuer.certificateAuthority == file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt") &&
      one(local.authentication.configuration.jwt).claimMappings.groups.prefix == "vault:" &&
      yamldecode(yamldecode(file("config/administrators.yaml")).manifest).roleRef.name == "cluster-admin" &&
      one(yamldecode(yamldecode(file("config/administrators.yaml")).manifest).subjects).name == "vault:src_infra_harbor_admins"
    )
    error_message = "Trust the Harbor Vault client and grant cluster administration only to Harbor administrators."
  }
}
