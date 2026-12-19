mock_provider "yandex" {
  mock_resource "yandex_kms_symmetric_key" {
    override_during = plan
    defaults = {
      id = "fixture-repo-key"
    }
  }
}

mock_provider "vault" {}

variables {
  folder_id          = "fixture-folder"
  service_account_id = "deployer"
}

run "protect_repository_objects" {
  command = plan

  assert {
    condition     = yandex_storage_bucket.repo.max_size == 1000000000000
    error_message = "Limit the repository bucket to 1 TB."
  }

  assert {
    condition = (
      yandex_storage_bucket.repo.folder_id == var.folder_id &&
      yandex_kms_symmetric_key.repo.folder_id == var.folder_id &&
      yandex_kms_symmetric_key.repo.deletion_protection &&
      try(yandex_storage_bucket.repo.server_side_encryption_configuration[0].rule[0].apply_server_side_encryption_by_default[0], null) == {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = "fixture-repo-key"
      }
    )
    error_message = "Encrypt uploads by default with the protected repository key in the bucket folder."
  }

  assert {
    condition = (
      one(yandex_storage_bucket.repo.versioning).enabled == false &&
      !yandex_storage_bucket.repo.force_destroy &&
      length(yandex_storage_bucket.repo.lifecycle_rule) == 0
    )
    error_message = "Suspend versioning without automatic expiry or forced deletion."
  }

  assert {
    condition = one(yandex_storage_bucket.repo.anonymous_access_flags) == {
      read        = false
      list        = false
      config_read = false
    }
    error_message = "Disallow anonymous object reads, listings and configuration reads."
  }
}

override_data {
  target = data.vault_generic_secret.writers
  values = { data_json = "{\"member_entity_ids\":[]}" }
}
