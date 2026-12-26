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
      local.api_rule.portSelector.protocol == "tcp" &&
      local.api_rule.portSelector.ports == [6443] &&
      toset(local.api_rule.ingress[*].subnet) == toset([
        "192.168.10.60/32", "10.244.0.0/16", "10.10.0.1/32",
        "${jsondecode(file("../../dev/dns/dnsconfig.json")).records.dev1_dc1.A.address}/32",
        "${jsondecode(file("../../vault/dns/dnsconfig.json")).records.host1.A.address}/32",
        "${jsondecode(file("../../victoria_metrics/dns/dnsconfig.json")).records.local.A.address}/32",
      ])
    )
    error_message = "Restrict the API to the node, pods, deployment host, Vault, metrics and the public gateway's WireGuard address."
  }

  assert {
    condition = (
      one(local.authentication.configuration.jwt).issuer.url == var.oidc_issuer &&
      one(one(local.authentication.configuration.jwt).issuer.audiences) == var.oidc_client_id &&
      one(local.authentication.configuration.jwt).issuer.certificateAuthority == file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt") &&
      one(local.authentication.configuration.jwt).claimMappings.groups.prefix == "vault:" &&
      yamldecode(yamldecode(file("config/administrators.yaml")).manifest).roleRef.name == "cluster-admin" &&
      one(yamldecode(yamldecode(file("config/administrators.yaml")).manifest).subjects).name == "vault:src_infra_flux_admins"
    )
    error_message = "Trust only the configured Vault issuer and bind its Flux administrators to cluster-admin."
  }
}
