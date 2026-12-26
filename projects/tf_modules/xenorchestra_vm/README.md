# Xen Orchestra VM

Use this module for template-based XCP-ng guests. The root selects the
Xen Orchestra provider, AppRole resource set, template, storage and network.
It owns the stable MAC, guest configuration and credentials. Include
`//projects/tf_modules/xenorchestra_vm` in the root's Bazel data for both
deployment and offline checks.

From an `infra/<component>/tf_setup` root:

```hcl
module "guest" {
  source = "../../../projects/tf_modules/xenorchestra_vm"

  name_label           = local.hostname
  template             = data.xenorchestra_template.guest.id
  resource_set         = data.xenorchestra_resource_set.guest.id
  sr_id                = data.xenorchestra_sr.guest.id
  network_id           = data.xenorchestra_network.guest.id
  mac_address          = local.mac
  cloud_config         = local.cloud_config
  cloud_network_config = local.cloud_network_config
}
```

The guest starts running with automatic power-on, two vCPUs, a 20 GiB boot
disk and a 20-minute create timeout. Set `expected_ip_cidr` when the guest
agent reports the address. Supply `data_disks` in device order with
`name_label`, `size_gib` and an optional `sr_id` per disk. The module returns
the VM `id` and provider-reported `disks`.

## Memory

`memory_max_mib` defaults to 4096. Omitting `memory_min_mib` sets the floor
to half the maximum rounded up to whole MiB. For example, a 2048 MiB
maximum gives a 1024 MiB minimum. Set both to the same value for fixed RAM.

Verify balloon support and size the minimum for the workload under load.
[XCP-ng can shrink a guest to its minimum during live migration](https://docs.xcp-ng.org/vms/).
Use fixed RAM when support or a safe floor is unknown. A dynamic range
does not guarantee immediate savings. Changing the maximum can restart the VM.

## Adoption

Set `boot_disk_size_gib` to match the existing disk in whole MiB. For example,
use `5122 / 1024` for a 5122 MiB boot disk.

Map existing resources to `module.guest.xenorchestra_vm.this` with Terraform
`moved` blocks. Preserve instance keys, storage, network identity and any
lifecycle protections. Check for replacement or disk removal in the owning
root's plan before an authorized apply.

## Lifecycle variants

Terraform requires literal lifecycle rules. Append one of these directories
to the module source path for guests that need an additional safeguard.
Each directory links to the same module and overrides only its lifecycle.
The Bazel dependency stays the same.

- `first_boot` ignores later cloud configuration changes and exposes the
  persisted `cloud_config` as a sensitive output for bootstrap identity.
- `seeded` ignores later template and cloud configuration changes and returns
  the original `template`. Use this for guests updated through their own API.
- `protected` sets `prevent_destroy` to block replacement and deletion while
  the resource remains in configuration. Keep the module call in place.
