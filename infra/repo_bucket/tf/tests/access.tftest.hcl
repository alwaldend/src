mock_provider "vault" {}

mock_provider "yandex" {
  mock_resource "yandex_kms_symmetric_key" {
    override_during = plan
    defaults        = { id = "repo-key" }
  }
}

variables {
  folder_id          = "fixture-folder"
  service_account_id = "deployer"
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

override_data {
  target = data.vault_generic_secret.writers
  values = { data_json = "{\"member_entity_ids\":[]}" }
}

run "scoped_uploads" {
  command = plan
  override_data {
    target = data.vault_generic_secret.writers
    values = { data_json = "{\"member_entity_ids\":[\"one\"]}" }
  }
  override_data {
    target = data.vault_generic_secret.writer["one"]
    values = { data_json = "{\"name\":\"src_repo_writer_example\",\"metadata\":{\"repo_bucket_prefix\":\"src/projects/example\"}}" }
  }
  override_resource {
    target          = yandex_iam_service_account.writer["example"]
    override_during = plan
    values          = { id = "upload" }
  }
  assert {
    condition = (
      jsondecode(yandex_storage_bucket_policy.writers.policy).Statement[4].Condition.Null["s3:if-none-match"] == "true" &&
      contains(yandex_storage_bucket_iam_binding.client["global_admins"].members, "serviceAccount:upload") &&
      !contains(yandex_storage_bucket_iam_binding.client["readers"].members, "serviceAccount:upload") &&
      jsondecode(yandex_storage_bucket_policy.writers.policy).Statement[2].Action == ["s3:GetObject", "s3:GetObjectVersion", "s3:ListBucket", "s3:ListBucketVersions"] &&
      [for rule in slice(jsondecode(yandex_storage_bucket_policy.writers.policy).Statement, 0, 3) : rule.Principal.CanonicalUser] == ["deployer", "writer", "reader"] &&
      yandex_kms_symmetric_key_iam_binding.writers[0].role == "kms.keys.encrypter" &&
      vault_kv_secret_v2.writer["example"].name == "alwaldend.com/vault1/approles/src_infra_repo_bucket/writers/example" &&
      jsondecode(yandex_storage_bucket_policy.writers.policy).Statement[3] == {
        Effect    = "Allow"
        Principal = { CanonicalUser = "upload" }
        Action    = ["s3:PutObject"]
        Resource  = ["arn:aws:s3:::${yandex_storage_bucket.repo.bucket}/src/projects/example/*"]
      }
    )
    error_message = "Grant the writer only encrypted uploads beneath its repository directory."
  }
}

run "reject_wildcard" {
  command = plan
  override_data {
    target = data.vault_generic_secret.writers
    values = { data_json = "{\"member_entity_ids\":[\"one\"]}" }
  }
  override_data {
    target = data.vault_generic_secret.writer["one"]
    values = { data_json = "{\"name\":\"src_repo_writer_example\",\"metadata\":{\"repo_bucket_prefix\":\"src/projects/*\"}}" }
  }
  expect_failures = [yandex_iam_service_account.writer["example"]]
}

run "protect_existing_keys_without_project_writers" {
  command = plan
  assert {
    condition = try(jsondecode(yandex_storage_bucket_policy.writers.policy).Statement[3] == {
      Effect    = "Deny"
      Principal = "*"
      Action    = ["s3:PutObject"]
      Resource  = ["arn:aws:s3:::${yandex_storage_bucket.repo.bucket}/*"]
      Condition = { Null = { "s3:if-none-match" = "true" } }
    }, false)
    error_message = "Reject unconditional writes for all clients, even with no project writers."
  }
}
