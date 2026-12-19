mock_provider "vault" {}

mock_provider "yandex" {
  mock_resource "yandex_kms_symmetric_key" {
    override_during = plan
    defaults        = { id = "repo-key" }
  }
}

variables {
  folder_id = "fixture-folder"
}

override_resource {
  target          = yandex_iam_service_account.client["readers"]
  override_during = plan
  values          = { id = "reader" }
}

override_resource {
  target          = yandex_iam_service_account.client["global_admins"]
  override_during = plan
  values          = { id = "writer" }
}

run "direct_bucket_access" {
  command = plan

  assert {
    condition = (
      keys(yandex_iam_service_account_static_access_key.client) == ["global_admins", "readers"] &&
      keys(vault_kv_secret_v2.client) == ["global_admins", "readers"] &&
      alltrue([for name, id in { readers = "reader", global_admins = "writer" } :
        yandex_iam_service_account_static_access_key.client[name].service_account_id == id &&
        vault_kv_secret_v2.client[name].name == "alwaldend.com/vault1/approles/src_infra_repo_bucket/${name}"
      ])
    )
    error_message = "Deliver two distinct client credentials at the exact paths protected by Vault."
  }

  assert {
    condition = (
      yandex_storage_bucket_iam_binding.client["readers"].role == "storage.viewer" &&
      yandex_storage_bucket_iam_binding.client["global_admins"].role == "storage.uploader" &&
      alltrue([for name, id in { readers = "reader", global_admins = "writer" } :
        yandex_storage_bucket_iam_binding.client[name].bucket == yandex_storage_bucket.repo.bucket &&
        yandex_storage_bucket_iam_binding.client[name].members == toset(["serviceAccount:${id}"])
      ])
    )
    error_message = "Allow bucket-wide reads for both clients and uploads only for global admins."
  }

  assert {
    condition = (
      yandex_kms_symmetric_key_iam_binding.client["readers"].role == "kms.keys.decrypter" &&
      yandex_kms_symmetric_key_iam_binding.client["global_admins"].role == "kms.keys.encrypterDecrypter" &&
      alltrue([for name, grant in yandex_kms_symmetric_key_iam_binding.client :
        grant.symmetric_key_id == "repo-key" && grant.members == yandex_storage_bucket_iam_binding.client[name].members
      ])
    )
    error_message = "Both clients must decrypt stored objects, and only the uploader needs encryption."
  }
}
