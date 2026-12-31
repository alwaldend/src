mock_provider "yandex" {
  mock_resource "yandex_vpc_security_group" {
    override_during = plan
    defaults        = { id = "builder-ssh" }
  }
}

variables { folder_id = "fixture-folder" }

run "disabled_by_default" {
  command = plan

  assert {
    condition = (
      length(yandex_compute_instance.builder) == 0 &&
      length(yandex_vpc_network.builder) == 0 &&
      length(yandex_vpc_subnet.builder) == 0 &&
      length(yandex_vpc_security_group.builder) == 0 &&
      output.address == null
    )
    error_message = "The default plan must leave no VM, boot disk, address or network."
  }
}

run "require_ssh_source" {
  command = plan
  variables { enabled = true }
  expect_failures = [var.ssh_ipv4]
}

run "reject_public_ssh" {
  command = plan
  variables {
    enabled  = true
    ssh_ipv4 = "0.0.0.0/0"
  }
  expect_failures = [var.ssh_ipv4]
}

run "rent_one_preemptible_builder" {
  command = plan
  variables {
    enabled  = true
    ssh_ipv4 = "192.0.2.14"
  }

  assert {
    condition = (
      length(yandex_compute_instance.builder) == 1 &&
      yandex_compute_instance.builder[0].platform_id == "standard-v4a" &&
      yandex_compute_instance.builder[0].scheduling_policy[0].preemptible &&
      yandex_compute_instance.builder[0].resources[0].cores == 96 &&
      yandex_compute_instance.builder[0].resources[0].core_fraction == 100 &&
      yandex_compute_instance.builder[0].resources[0].memory == 192
    )
    error_message = "Request exactly one 96-vCPU, 192 GiB preemptible AMD Zen 4 VM."
  }

  assert {
    condition = (
      yandex_compute_instance.builder[0].boot_disk[0].auto_delete &&
      yandex_compute_instance.builder[0].boot_disk[0].initialize_params[0].type == "network-ssd" &&
      yandex_compute_instance.builder[0].boot_disk[0].initialize_params[0].size == 900 &&
      length(yandex_compute_instance.builder[0].secondary_disk) == 0
    )
    error_message = "Delete the only 900 GiB network SSD with the VM."
  }

  assert {
    condition = (
      yandex_compute_instance.builder[0].zone == "ru-central1-d" &&
      yandex_vpc_subnet.builder[0].zone == "ru-central1-d" &&
      one(yandex_compute_instance.builder[0].network_interface).nat &&
      one(one(yandex_compute_instance.builder[0].network_interface).security_group_ids) == "builder-ssh" &&
      one(yandex_vpc_security_group.builder[0].ingress).protocol == "TCP" &&
      one(yandex_vpc_security_group.builder[0].ingress).port == 22 &&
      one(one(yandex_vpc_security_group.builder[0].ingress).v4_cidr_blocks) == "192.0.2.14/32" &&
      !yamldecode(yandex_compute_instance.builder[0].metadata["user-data"]).ssh_pwauth
    )
    error_message = "Use the requested zone and allow only key-based SSH from the operator."
  }
}

run "override_resources_and_zone" {
  command = plan
  variables {
    enabled  = true
    ssh_ipv4 = "192.0.2.15"
    zone     = "ru-central1-a"
    size     = { cores = 288, memory_gib = 576, disk_gib = 1024 }
  }

  assert {
    condition = (
      yandex_compute_instance.builder[0].resources[0].cores == 288 &&
      yandex_compute_instance.builder[0].resources[0].memory == 576 &&
      yandex_compute_instance.builder[0].boot_disk[0].initialize_params[0].size == 1024 &&
      yandex_compute_instance.builder[0].zone == "ru-central1-a" &&
      yandex_vpc_subnet.builder[0].zone == "ru-central1-a" &&
      yandex_compute_instance.builder[0].scheduling_policy[0].preemptible &&
      yandex_compute_instance.builder[0].boot_disk[0].auto_delete
    )
    error_message = "Use the supplied resources and zone without changing preemption or disk lifetime."
  }
}
