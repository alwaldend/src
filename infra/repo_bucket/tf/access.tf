locals {
  clients = {
    readers = {
      storage = "storage.viewer"
      kms     = "kms.keys.decrypter"
    }
    global_admins = {
      storage = "storage.uploader"
      kms     = "kms.keys.encrypterDecrypter"
    }
  }
}

resource "yandex_iam_service_account" "client" {
  for_each  = local.clients
  folder_id = var.folder_id
  name      = "repo-${replace(each.key, "_", "-")}"
}

resource "yandex_storage_bucket_iam_binding" "client" {
  for_each = local.clients
  bucket   = yandex_storage_bucket.repo.bucket
  role     = each.value.storage
  # Object Storage checks IAM first, then restricts each writer by policy.
  depends_on = [yandex_storage_bucket_policy.writers]
  members = concat(
    ["serviceAccount:${yandex_iam_service_account.client[each.key].id}"],
    each.value.storage == "storage.uploader" ? [for writer in yandex_iam_service_account.writer : "serviceAccount:${writer.id}"] : [],
  )
}

resource "yandex_kms_symmetric_key_iam_binding" "client" {
  for_each         = local.clients
  symmetric_key_id = yandex_kms_symmetric_key.repo.id
  role             = each.value.kms
  members          = ["serviceAccount:${yandex_iam_service_account.client[each.key].id}"]
}

resource "yandex_iam_service_account_static_access_key" "client" {
  for_each           = yandex_iam_service_account.client
  service_account_id = each.value.id
}

resource "vault_kv_secret_v2" "client" {
  for_each = yandex_iam_service_account_static_access_key.client
  depends_on = [
    yandex_storage_bucket_iam_binding.client,
    yandex_kms_symmetric_key_iam_binding.client,
  ]

  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_repo_bucket/${each.key}"
  data_json_wo = jsonencode({
    bucket     = yandex_storage_bucket.repo.bucket
    access_key = each.value.access_key
    secret_key = each.value.secret_key
  })
  # Republish the write-only payload when a key is replaced.
  data_json_wo_version = parseint(substr(sha256(each.value.id), 0, 12), 16)
}
