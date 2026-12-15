mock_provider "yandex" {}

variables {
  folder_id      = "fixture-folder"
  staging_bucket = "fixture-staging-images"
}

run "staging_storage" {
  command = plan

  assert {
    condition     = one(yandex_compute_instance.staging.network_interface).ip_address == "10.39.0.19" && one(yandex_vpc_subnet.staging.v4_cidr_blocks) == "10.39.0.0/24"
    error_message = "Keep the staging address and subnet compatible with the pinned boot image."
  }

  assert {
    condition     = alltrue([for disk in yandex_compute_instance.staging.secondary_disk : !disk.auto_delete && disk.device_name == "site-acme"]) && length(yandex_compute_instance.staging.secondary_disk) == 1
    error_message = "Staging needs one retained ACME disk."
  }
  assert {
    condition     = yandex_compute_instance.staging.boot_disk[0].initialize_params[0].image_id != yandex_compute_disk.staging_state.image_id
    error_message = "The initial state and boot images must differ."
  }
}

run "production_storage" {
  command = plan

  assert {
    condition     = one(yandex_compute_instance.production.network_interface).ip_address == "10.40.0.19" && one(yandex_vpc_subnet.production.v4_cidr_blocks) == "10.40.0.0/24" && yandex_dns_recordset.production.name == "host1.yc.website.alwaldend.com."
    error_message = "Keep the production address, subnet and origin compatible with the pinned boot image."
  }

  assert {
    condition     = length(yandex_compute_instance.production.secondary_disk) == 1 && alltrue([for disk in yandex_compute_instance.production.secondary_disk : !disk.auto_delete && disk.device_name == "site-acme"])
    error_message = "Production needs one retained ACME volume."
  }
  assert {
    condition     = yandex_compute_instance.production.boot_disk[0].initialize_params[0].image_id != yandex_compute_instance.staging.boot_disk[0].initialize_params[0].image_id && yandex_compute_disk.production_state.name != yandex_compute_disk.staging_state.name
    error_message = "Staging and production need distinct boot images and state disks."
  }
}
