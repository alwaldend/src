# Generate real machine configurations locally. No VM, Vault or Talos API calls.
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
  target = talos_cluster.this
}

override_resource {
  target = talos_machine_configuration_apply.node
}

variables {
  vault            = { mount = "lab-secrets", path = "clusters/lab/talos" }
  cluster_name     = "lab"
  cluster_endpoint = "https://api.lab.example.org:6443"
  bootstrap_node   = "alpha"
  xcpng = {
    template           = "Talos NoCloud"
    storage_repository = "lab storage"
    network            = "lab LAN"
    resource_set       = "lab"
  }
  network = {
    gateway       = "192.0.2.1"
    prefix_length = 25
  }
  patches = {
    controlplane = [
      file("examples/firewall.yaml"),
      <<-PATCH
        apiVersion: v1alpha1
        kind: KubeInlineManifestConfig
        name: lab-bootstrap
        manifest: |
          apiVersion: v1
          kind: Namespace
          metadata:
            name: lab
      PATCH
    ]
  }
  nodes = {
    alpha = { machine_type = "controlplane", hostname = "cp.lab.example.org", address = "192.0.2.10" }
    beta  = { machine_type = "worker", hostname = "worker.lab.example.org", address = "192.0.2.11", cpus = 4 }
  }
}

run "provision" {
  command = apply
  override_data {
    target = data.xenorchestra_template.guest
    values = { id = "00000000-0000-4000-8000-000000000001" }
  }
  assert {
    condition = (
      length(module.node) == 2 &&
      local.nodes["alpha"].mac == "02:39:a9:72:c2:19" &&
      alltrue([for k, vm in module.node :
        vm.template == data.xenorchestra_template.guest.id &&
        vm.disks[0].name_label == "${var.nodes[k].hostname} boot" &&
        yamldecode(local.network_config[k]).version == 1 &&
        yamldecode(local.network_config[k]).config[0].name == "eth0" &&
        yamldecode(local.network_config[k]).config[0].subnets[0].type == "static" &&
        yamldecode(local.network_config[k]).config[0].subnets[0].address == "${var.nodes[k].address}/25" &&
        yamldecode(local.network_config[k]).config[0].subnets[0].gateway == "192.0.2.1" &&
        yamldecode(local.network_config[k]).config[0].mac_address == local.nodes[k].mac
      ])
    )
    error_message = "Each VM must clone the selected template with its own NIC, address and storage."
  }
  assert {
    condition = (
      talos_cluster.this.node == "192.0.2.10" &&
      toset(talos_cluster.this.control_plane_nodes) == toset(["192.0.2.10"]) &&
      alltrue([for k, config in data.talos_machine_configuration.node :
        strcontains(config.machine_configuration, "https://api.lab.example.org:6443") &&
        strcontains(config.machine_configuration, "hostname: ${var.nodes[k].hostname}") &&
        alltrue([for marker in ["lab-bootstrap", "name: kubernetes-api", "198.51.100.10/32", "192.0.2.11/32"] :
          strcontains(config.machine_configuration, marker) == (k == "alpha")
        ])
      ])
    )
    error_message = "Apply role-specific configuration and bootstrap only the selected control plane."
  }
  assert {
    condition = alltrue([for config in data.talos_machine_configuration.node :
      one([for doc in split("\n---\n", config.machine_configuration) :
        yamldecode(doc).nameservers[*].address if try(yamldecode(doc).kind, "") == "ResolverConfig"
      ]) == [var.network.gateway] &&
      one([for doc in split("\n---\n", config.machine_configuration) :
        { name = yamldecode(doc).name, ca = trimspace(yamldecode(doc).ca) }
        if try(yamldecode(doc).kind, "") == "RegistryTLSConfig"
        ]) == {
        name = "forgejo.alwaldend.com"
        ca   = trimspace(file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt"))
      }
    ])
    error_message = "Every node must use gateway DNS and trust the internal server CA only for Forgejo image pulls."
  }
  assert {
    condition = alltrue([for k, vm in module.node :
      [for disk in vm.disks : disk.size / pow(1024, 3)] == [20, 32, 16, k == "alpha" ? 20 : 64]
    ])
    error_message = "Give each VM a boot disk, /var, logs and a dedicated etcd or containerd disk."
  }
  assert {
    condition = alltrue([for k, config in data.talos_machine_configuration.node :
      length(regexall("kind: UnattendedInstallConfig", config.machine_configuration)) == 1 &&
      strcontains(config.machine_configuration, "/dev/sda") &&
      { for doc in split("\n---\n", config.machine_configuration) :
        yamldecode(doc).name => {
          match = yamldecode(doc).provisioning.diskSelector.match
          grow  = try(yamldecode(doc).provisioning.grow, false)
        } if try(yamldecode(doc).kind, "") == "VolumeConfig" && can(yamldecode(doc).provisioning)
        } == { for name, size in merge({ EPHEMERAL = 32, LOG = 16 }, k == "alpha" ? { ETCD = 20 } : { CRI = 64 }) :
        name => {
          match = "!system_disk && !disk.readonly && !disk.cdrom && disk.size == ${size}u * GiB"
          grow  = true
        }
      }
    ])
    error_message = "Isolate LOG on every node, leave kubelet on /var and never select the system disk for data."
  }
  assert {
    condition = (
      vault_kv_secret_v2.talos.mount == "lab-secrets" &&
      vault_kv_secret_v2.talos.name == "clusters/lab/talos" &&
      vault_kv_secret_v2.talos.data_json_wo_version > 0 &&
      issensitive(local.access_config) &&
      toset(keys(jsondecode(local.access_config))) == toset(["kubernetes_ca", "talos_ca", "talos_crt", "talos_key"]) &&
      startswith(jsondecode(local.access_config).kubernetes_ca, "-----BEGIN CERTIFICATE-----") &&
      startswith(base64decode(jsondecode(local.access_config).talos_crt), "-----BEGIN CERTIFICATE-----") &&
      length(jsondecode(local.access_config).talos_key) > 0
    )
    error_message = "Publish only the required client material."
  }
}

# Pin the NIC identities so edits to patch handling cannot silently renumber guests.
run "same_hostname_in_another_cluster" {
  command = plan
  variables {
    cluster_name = "other"
  }
  assert {
    condition = (
      local.nodes["alpha"].mac == "02:52:4e:ed:32:8e" &&
      yamldecode(local.network_config["alpha"]).config[0].mac_address == "02:52:4e:ed:32:8e"
    )
    error_message = "The same hostname in another cluster must have its own stable NIC and matching NoCloud address."
  }
}

run "advance_template" {
  command = plan
  variables {
    nodes = {
      alpha = { machine_type = "controlplane", hostname = "cp.lab.example.org", address = "192.0.2.10" }
      beta  = { machine_type = "worker", hostname = "worker.lab.example.org", address = "192.0.2.11", cpus = 4 }
      gamma = { machine_type = "worker", hostname = "new.lab.example.org", address = "192.0.2.12" }
    }
  }
  override_data {
    target = data.xenorchestra_template.guest
    values = { id = "00000000-0000-4000-8000-000000000002" }
  }
  assert {
    condition = (
      module.node["gamma"].template == "00000000-0000-4000-8000-000000000002" &&
      alltrue([for name in ["alpha", "beta"] : module.node[name].template == "00000000-0000-4000-8000-000000000001"])
    )
    error_message = "Advancing a template must not replace existing VM disks."
  }
}

run "reject_worker_bootstrap" {
  command = plan
  variables { bootstrap_node = "beta" }
  expect_failures = [var.bootstrap_node]
}

run "reject_duplicate_addresses" {
  command = plan
  variables {
    nodes = {
      alpha = { machine_type = "controlplane", hostname = "alpha", address = "192.0.2.11" }
      beta  = { machine_type = "worker", hostname = "beta", address = "192.0.2.11" }
    }
  }
  expect_failures = [var.nodes]
}

run "reject_absent_bootstrap" {
  command = plan
  variables { bootstrap_node = "missing" }
  expect_failures = [var.bootstrap_node]
}

run "reject_duplicate_hostnames" {
  command = plan
  variables {
    nodes = {
      alpha = { machine_type = "controlplane", address = "192.0.2.10" }
      beta  = { machine_type = "worker", hostname = "Alpha", address = "192.0.2.11" }
    }
  }
  expect_failures = [var.nodes]
}

run "multiple_control_planes" {
  command = apply
  variables {
    vault          = { path = "clusters/another/talos" }
    bootstrap_node = "second"
    patches        = {}
    nodes = {
      first  = { machine_type = "controlplane", hostname = "first", address = "192.0.2.10" }
      second = { machine_type = "controlplane", hostname = "second", address = "192.0.2.11" }
      third  = { machine_type = "controlplane", hostname = "third", address = "192.0.2.12" }
      fourth = { machine_type = "worker", address = "192.0.2.13" }
    }
  }
  assert {
    condition = (
      module.node["fourth"].disks[0].name_label == "fourth boot" &&
      strcontains(data.talos_machine_configuration.node["fourth"].machine_configuration, "hostname: fourth") &&
      alltrue([for config in data.talos_machine_configuration.node :
        !strcontains(config.machine_configuration, "name: kubernetes-api") &&
        strcontains(config.machine_configuration, "name: LOG")
      ])
    )
    error_message = "Nodes without caller patches must retain their hostname and storage without an API firewall rule."
  }
  assert {
    condition = (
      vault_kv_secret_v2.talos.mount == "secrets" &&
      vault_kv_secret_v2.talos.name == "clusters/another/talos" &&
      talos_cluster.this.node == "192.0.2.11" &&
      toset(talos_cluster.this.control_plane_nodes) == toset(["192.0.2.10", "192.0.2.11", "192.0.2.12"]) &&
      length(output.vm_ids) == 4 && length(distinct([for network in local.network_config : yamldecode(network).config[0].mac_address])) == 4
    )
    error_message = "Bootstrap the selected member and check every control plane, excluding workers."
  }
}

run "custom_nameservers_without_forgejo" {
  command = apply
  variables {
    network = {
      gateway       = "192.0.2.1"
      prefix_length = 25
      nameservers   = ["192.0.2.3", "192.0.2.2"]
    }
    trust_forgejo_registry = false
  }
  assert {
    condition = alltrue([for config in data.talos_machine_configuration.node :
      tolist(one([for doc in split("\n---\n", config.machine_configuration) :
        yamldecode(doc).nameservers[*].address if try(yamldecode(doc).kind, "") == "ResolverConfig"
      ])) == var.network.nameservers &&
      !strcontains(config.machine_configuration, "forgejo.alwaldend.com")
    ])
    error_message = "Explicit DNS servers must replace the gateway in order and registry trust must be optional."
  }
}

run "omit_nameservers" {
  command = apply
  variables {
    network = { gateway = "192.0.2.1", prefix_length = 25, nameservers = [] }
  }
  assert {
    condition = alltrue([for config in data.talos_machine_configuration.node :
      alltrue([for doc in split("\n---\n", config.machine_configuration) :
        try(length(yamldecode(doc).nameservers), 0) == 0 if try(yamldecode(doc).kind, "") == "ResolverConfig"
      ]) &&
      strcontains(config.machine_configuration, "forgejo.alwaldend.com")
    ])
    error_message = "An empty list must omit the resolver patch without disabling registry trust."
  }
}

run "reject_network_address" {
  command = plan
  variables {
    network = {
      gateway       = "192.0.2.0"
      prefix_length = 25
    }
  }
  expect_failures = [var.network]
}

run "patch_precedence" {
  command = apply
  variables {
    network = { gateway = "192.0.2.1", prefix_length = 25, nameservers = [] }
    nodes = {
      alpha = { machine_type = "controlplane", address = "192.0.2.10" }
      beta  = { machine_type = "worker", address = "192.0.2.11" }
      gamma = {
        machine_type = "worker"
        address      = "192.0.2.12"
        patches = [for port in [4000, 5000] : yamlencode({
          apiVersion = "v1alpha1"
          kind       = "EventSinkConfig"
          endpoint   = "192.0.2.20:${port}"
        })]
      }
    }
    patches = {
      common = [<<-PATCH
        apiVersion: v1alpha1
        kind: EventSinkConfig
        endpoint: 192.0.2.20:2000
        ---
        apiVersion: v1alpha1
        kind: ResolverConfig
        nameservers:
          - address: 192.0.2.4
      PATCH
      ]
      worker = [<<-PATCH
        apiVersion: v1alpha1
        kind: EventSinkConfig
        endpoint: 192.0.2.20:3000
      PATCH
      ]
    }
  }
  # Existing VMs retain their initial NoCloud seed. Check the desired Talos configuration.
  assert {
    condition = alltrue([for key, port in { alpha = 2000, beta = 3000, gamma = 5000 } :
      strcontains(data.talos_machine_configuration.node[key].machine_configuration, "192.0.2.20:${port}") &&
      one([for doc in split("\n---\n", data.talos_machine_configuration.node[key].machine_configuration) :
        yamldecode(doc).nameservers[*].address if try(yamldecode(doc).kind, "") == "ResolverConfig"
      ]) == ["192.0.2.4"]
    ])
    error_message = "Apply common, role and node patches in order without leaking overrides to peers."
  }
}

run "lone_control_plane_keeps_default_taint" {
  command = apply
  variables {
    nodes = { alpha = { machine_type = "controlplane", address = "192.0.2.10" } }
  }
  assert {
    condition = one([
      for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
      yamldecode(doc).taints["node-role.kubernetes.io/control-plane"] if try(yamldecode(doc).kind, "") == "KubeNodeConfig"
    ]) == "NoSchedule"
    error_message = "A lone control plane must keep its scheduling taint unless the caller opts in."
  }
}

run "single_node" {
  command = apply
  variables {
    single_node = true
    nodes       = { alpha = { machine_type = "controlplane", address = "192.0.2.10" } }
  }
  assert {
    condition = (
      keys(output.vm_ids) == ["alpha"] &&
      toset(talos_cluster.this.control_plane_nodes) == toset([talos_cluster.this.node]) &&
      one([
        for node in [for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) : yamldecode(doc)] :
        contains(keys(node.labels), "node-role.kubernetes.io/control-plane") &&
        contains(keys(node.labels), "node.kubernetes.io/exclude-from-external-load-balancers") &&
        !can(node.taints["node-role.kubernetes.io/control-plane"]) if try(node.kind, "") == "KubeNodeConfig"
      ])
    )
    error_message = "The only VM must bootstrap the cluster and allow workloads while retaining its control-plane labels."
  }
}

run "single_node_caller_precedence" {
  command = apply
  variables {
    single_node = true
    nodes       = { alpha = { machine_type = "controlplane", address = "192.0.2.10" } }
    patches = {
      common = [<<-PATCH
        apiVersion: v1alpha1
        kind: KubeNodeConfig
        taints:
          node-role.kubernetes.io/control-plane: PreferNoSchedule
      PATCH
      ]
    }
  }
  assert {
    condition = one([
      for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
      yamldecode(doc).taints["node-role.kubernetes.io/control-plane"] if try(yamldecode(doc).kind, "") == "KubeNodeConfig"
    ]) == "PreferNoSchedule"
    error_message = "Caller patches must still be able to customize scheduling on the single node."
  }
}

run "reject_single_node_with_worker" {
  command = plan
  variables { single_node = true }
  expect_failures = [var.single_node]
}

run "reject_low_memory_minimum" {
  command = plan
  variables {
    nodes = { alpha = { machine_type = "controlplane", address = "192.0.2.10", memory_min_gib = 0 } }
  }
  expect_failures = [var.nodes]
}

run "reject_inverted_memory_range" {
  command = plan
  variables {
    nodes = { alpha = { machine_type = "controlplane", address = "192.0.2.10", memory_min_gib = 3, memory_gib = 2 } }
  }
  expect_failures = [var.nodes]
}

run "per_node_memory_limits" {
  command = plan
  variables {
    nodes = {
      alpha = { machine_type = "controlplane", address = "192.0.2.10", memory_min_gib = 2 }
      beta  = { machine_type = "worker", address = "192.0.2.11", memory_gib = 6 }
    }
  }
  assert {
    condition = (
      local.nodes.alpha.memory_min_mib == 2048 && local.nodes.alpha.memory_max_mib == 4096 &&
      local.nodes.beta.memory_min_mib == 6144 && local.nodes.beta.memory_max_mib == 6144
    )
    error_message = "Use the requested 2–4 GiB range and preserve fixed 6 GiB RAM on the other node."
  }
}

run "bootstrap_flux_admin" {
  command = apply
  variables {
    flux_admin = true
    patches    = {}
  }
  assert {
    condition = (
      output.flux_username == "flux-admin:system:serviceaccount:lab:lab-deployer" &&
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        yamldecode(yamldecode(doc).manifest) if try(yamldecode(doc).kind, "") == "KubeInlineManifestConfig"
        ]) == {
        apiVersion = "rbac.authorization.k8s.io/v1"
        kind       = "ClusterRoleBinding"
        metadata   = { name = "flux-deployer" }
        roleRef    = { apiGroup = "rbac.authorization.k8s.io", kind = "ClusterRole", name = "cluster-admin" }
        subjects   = [{ apiGroup = "rbac.authorization.k8s.io", kind = "User", name = output.flux_username }]
      } &&
      !strcontains(data.talos_machine_configuration.node["beta"].machine_configuration, "ClusterRoleBinding")
    )
    error_message = "Bind only the mapped deployment user to cluster-admin on the control plane."
  }
  assert {
    condition = one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
      one(yamldecode(doc).configuration.jwt) if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
      ]) == {
      issuer               = { url = "https://flux.example.org:6443", audiences = ["lab"], certificateAuthority = "test-flux-ca" }
      claimValidationRules = [{ claim = "sub", requiredValue = "system:serviceaccount:lab:lab-deployer" }]
      claimMappings        = { username = { claim = "sub", prefix = "flux-admin:" } }
    }
    error_message = "Administrator mode must preserve the issuer, audience and exact deployment account check."
  }
}

run "trust_flux_by_default" {
  command = apply
  variables {
    patches = {}
    kubernetes_api = {
      allowed_subnets = ["192.0.2.10/32", "10.244.0.0/16"]
      vault_oidc      = { issuer = "https://vault.example.org", audience = "client" }
    }
  }
  assert {
    condition = (
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        [for jwt in yamldecode(doc).configuration.jwt : jwt if jwt.issuer.url == "https://flux.example.org:6443"]
        if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
        ]) == [{
        issuer               = { url = "https://flux.example.org:6443", audiences = ["lab"], certificateAuthority = "test-flux-ca" }
        claimValidationRules = [{ claim = "sub", requiredValue = "system:serviceaccount:lab:lab-deployer" }]
        claimMappings        = { username = { claim = "sub", prefix = "flux:" } }
      }] &&
      !strcontains(data.talos_machine_configuration.node["beta"].machine_configuration, "flux.example.org") &&
      !strcontains(data.talos_machine_configuration.node["alpha"].machine_configuration, "ClusterRoleBinding") &&
      output.flux_username == "flux:system:serviceaccount:lab:lab-deployer" &&
      output.flux_username != run.bootstrap_flux_admin.flux_username
    )
    error_message = "Only control planes may trust the exact cluster-specific Flux subject and audience without mapping groups."
  }
  assert {
    condition = one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
      one([for jwt in yamldecode(doc).configuration.jwt : jwt if jwt.issuer.url == "https://vault.example.org"])
      if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
      ]) == {
      issuer = {
        url                  = "https://vault.example.org"
        audiences            = ["client"]
        certificateAuthority = file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt")
      }
      claimMappings = {
        username = { claim = "sub", prefix = "vault:" }
        groups   = { claim = "groups", prefix = "vault:" }
      }
    }
    error_message = "Keep the separate Vault client, CA and administrator group mapping when Flux is enabled."
  }
  assert {
    condition = (
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        toset(yamldecode(doc).ingress[*].subnet)
        if try(yamldecode(doc).name == "kubernetes-api" && yamldecode(doc).portSelector == { protocol = "tcp", ports = [6443] }, false)
      ]) == toset(["192.0.2.10/32", "10.244.0.0/16", "192.0.2.60/32"]) &&
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        yamldecode(doc).configuration.anonymous.conditions[*].path if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
      ]) == ["/livez", "/readyz"]
    )
    error_message = "Append just the Flux host and keep anonymous requests limited to health."
  }
}

run "issuer_discovery_without_self_trust" {
  command = apply
  variables {
    flux_disabled = true
    patches       = {}
    kubernetes_api = {
      allowed_subnets  = ["192.0.2.10/32"]
      vault_oidc       = { issuer = "https://vault.example.org", audience = "client" }
      issuer_discovery = true
    }
  }
  assert {
    condition = (
      length(data.vault_kv_secret_v2.flux) == 0 &&
      output.flux_username == null &&
      !strcontains(data.talos_machine_configuration.node["alpha"].machine_configuration, "ClusterRoleBinding") &&
      !strcontains(data.talos_machine_configuration.node["alpha"].machine_configuration, "192.0.2.60/32") &&
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        yamldecode(doc).configuration.anonymous.conditions[*].path if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
      ]) == ["/livez", "/readyz", "/.well-known/openid-configuration", "/openid/v1/jwks"] &&
      one([for doc in split("\n---\n", data.talos_machine_configuration.node["alpha"].machine_configuration) :
        one(yamldecode(doc).configuration.jwt).issuer.url if try(yamldecode(doc).kind, "") == "KubeAuthenticationConfig"
      ]) == "https://vault.example.org"
    )
    error_message = "The hub must bootstrap independently, keep Vault login and expose only health and service account discovery."
  }
}

run "reject_admin_without_trust" {
  command = plan
  variables {
    flux_disabled = true
    flux_admin    = true
  }
  expect_failures = [var.flux_admin]
}

run "reject_reserved_target_namespace" {
  command = plan
  variables { cluster_name = "kube-system" }
  expect_failures = [var.flux_disabled]
}
