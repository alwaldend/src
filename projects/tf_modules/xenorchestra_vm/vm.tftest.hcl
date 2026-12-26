mock_provider "xenorchestra" {}

variables {
  name_label   = "service"
  template     = "00000000-0000-4000-8000-000000000001"
  resource_set = "00000000-0000-4000-8000-000000000002"
  network_id   = "00000000-0000-4000-8000-000000000003"
  mac_address  = "02:00:00:00:00:01"
  sr_id        = "00000000-0000-4000-8000-000000000004"
}

run "defaults" {
  command = plan
  assert {
    condition = (
      xenorchestra_vm.this.cpus == 2 &&
      xenorchestra_vm.this.memory_min == 2147483648 &&
      xenorchestra_vm.this.memory_max == 4294967296 &&
      xenorchestra_vm.this.auto_poweron &&
      xenorchestra_vm.this.power_state == "Running" &&
      xenorchestra_vm.this.timeouts.create == "20m"
    )
    error_message = "Expected an autostarting two-CPU guest with 2–4 GiB dynamic RAM."
  }
  assert {
    condition = (
      one(xenorchestra_vm.this.disk).size == 21474836480 &&
      one(xenorchestra_vm.this.disk).name_label == "service boot" &&
      one(xenorchestra_vm.this.network).mac_address == var.mac_address
    )
    error_message = "Expected one 20 GiB boot disk and the supplied MAC."
  }
}

run "small_guest" {
  command = plan
  variables {
    memory_max_mib = 2048
  }
  assert {
    condition     = xenorchestra_vm.this.memory_min == 1073741824 && xenorchestra_vm.this.memory_max == 2147483648
    error_message = "The default minimum must follow the configured maximum."
  }
}

run "fixed_guest_with_cache" {
  command = plan
  variables {
    cpus               = 8
    memory_min_mib     = 16384
    memory_max_mib     = 16384
    boot_disk_size_gib = 500
    expected_ip_cidr   = "192.0.2.1/32"
    data_disks = [
      { name_label = "data", size_gib = 40 },
      { name_label = "cache", size_gib = 800, sr_id = "00000000-0000-4000-8000-000000000005" },
    ]
  }
  assert {
    condition = (
      xenorchestra_vm.this.cpus == 8 &&
      xenorchestra_vm.this.memory_min == 17179869184 &&
      xenorchestra_vm.this.memory_max == 17179869184 &&
      one(xenorchestra_vm.this.network).expected_ip_cidr == "192.0.2.1/32"
    )
    error_message = "Explicit equal bounds must disable ballooning and preserve the address check."
  }
  assert {
    condition = (
      xenorchestra_vm.this.disk[0].size == 536870912000 &&
      xenorchestra_vm.this.disk[1].name_label == "data" &&
      xenorchestra_vm.this.disk[1].sr_id == var.sr_id &&
      xenorchestra_vm.this.disk[2].name_label == "cache" &&
      xenorchestra_vm.this.disk[2].sr_id == var.data_disks[1].sr_id
    )
    error_message = "Keep the boot disk first, preserve device order and honor per-disk repositories."
  }
}

run "invalid_range" {
  command = plan
  variables {
    memory_min_mib = 4097
  }
  expect_failures = [var.memory_min_mib]
}

run "zero_minimum" {
  command = plan
  variables {
    memory_min_mib = 0
  }
  expect_failures = [var.memory_min_mib]
}

run "fractional_maximum" {
  command = plan
  variables {
    memory_max_mib = 2048.5
  }
  expect_failures = [var.memory_max_mib]
}

run "custom_floor" {
  command = plan
  variables {
    memory_min_mib = 3072
    auto_poweron   = false
    power_state    = "Halted"
  }
  assert {
    condition = (
      xenorchestra_vm.this.memory_min == 3221225472 &&
      xenorchestra_vm.this.memory_max == 4294967296 &&
      !xenorchestra_vm.this.auto_poweron &&
      xenorchestra_vm.this.power_state == "Halted"
    )
    error_message = "Use the requested dynamic floor and power policy."
  }
}

run "first_boot" {
  module {
    source = "./first_boot"
  }
  variables {
    cloud_config = "initial seed"
  }
  assert {
    condition     = output.cloud_config == "initial seed"
    error_message = "Expose the persisted bootstrap configuration to the trusted caller."
  }
}

run "keep_bootstrap_identity" {
  command = plan
  module {
    source = "./first_boot"
  }
  variables {
    cloud_config = "new ephemeral seed"
  }
  assert {
    condition     = output.cloud_config == "initial seed"
    error_message = "A fresh injector value must not rotate the guest identity."
  }
}

run "existing_boot_disk" {
  command = plan
  variables {
    boot_disk_size_gib = 5122 / 1024
  }
  assert {
    condition     = one(xenorchestra_vm.this.disk).size == 5370806272
    error_message = "Keep the exact capacity of a 5122 MiB boot disk."
  }
}

run "fractional_boot_mib" {
  command = plan
  variables {
    boot_disk_size_gib = 5122.5 / 1024
  }
  expect_failures = [var.boot_disk_size_gib]
}

run "zero_boot_disk" {
  command = plan
  variables {
    boot_disk_size_gib = 0
  }
  expect_failures = [var.boot_disk_size_gib]
}
