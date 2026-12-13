mock_provider "yandex" {}

variables {
  folder_id      = "fixture-folder"
  staging_bucket = "fixture-staging-images"
}

run "staging_storage" {
  command = plan

  assert {
    condition     = alltrue([for disk in yandex_compute_instance.staging.secondary_disk : !disk.auto_delete && disk.device_name == "site-acme"]) && length(yandex_compute_instance.staging.secondary_disk) == 1
    error_message = "Staging needs one retained ACME disk."
  }
  assert {
    condition     = yandex_compute_instance.staging.boot_disk[0].initialize_params[0].image_id != yandex_compute_disk.staging_state.image_id
    error_message = "The initial state and boot images must differ."
  }
}
