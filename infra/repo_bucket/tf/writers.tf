variable "service_account_id" {
  type        = string
  description = "Folder administrator used by the bucket Terraform root."
}

data "vault_generic_secret" "writers" {
  path = "identity/group/name/src_infra_repo_bucket_writers"
}

data "vault_generic_secret" "writer" {
  for_each = toset(coalesce(nonsensitive(jsondecode(data.vault_generic_secret.writers.data_json).member_entity_ids), []))
  path     = "identity/entity/id/${each.key}"
}

locals {
  # Only the identity name and repository path are public.
  writers = {
    for entity in data.vault_generic_secret.writer :
    regex("^src_repo_writer_([a-z0-9_]+)$", nonsensitive(jsondecode(entity.data_json).name))[0] =>
    nonsensitive(jsondecode(entity.data_json).metadata.repo_bucket_prefix)
  }
}

resource "yandex_iam_service_account" "writer" {
  for_each  = local.writers
  folder_id = var.folder_id
  name      = "repo-upload-${replace(each.key, "_", "-")}"

  lifecycle {
    precondition {
      condition = (
        can(regex("^src/(data|projects|users)/[a-zA-Z0-9_-][a-zA-Z0-9_.-]*(/[a-zA-Z0-9_-][a-zA-Z0-9_.-]*)*$", each.value)) &&
        alltrue([for name, prefix in local.writers : name == each.key || !startswith("${each.value}/", "${prefix}/")])
      )
      error_message = "Each upload prefix must be a distinct, non-overlapping repository directory."
    }
  }
}

resource "yandex_storage_bucket_policy" "writers" {
  bucket = yandex_storage_bucket.repo.bucket
  policy = jsonencode({
    Version = "2012-10-17"
    # The policy also gates existing IAM permissions, including Terraform refresh.
    Statement = concat([for client in [
      {
        # Only the existing folder administrator manages bucket settings.
        id      = var.service_account_id
        actions = ["s3:*"]
      },
      {
        id      = yandex_iam_service_account.client["global_admins"].id
        actions = ["s3:GetObject", "s3:GetObjectVersion", "s3:ListBucket", "s3:ListBucketVersions", "s3:PutObject", "s3:AbortMultipartUpload", "s3:ListMultipartUploadParts", "s3:ListBucketMultipartUploads"]
      },
      {
        id      = yandex_iam_service_account.client["readers"].id
        actions = ["s3:GetObject", "s3:GetObjectVersion", "s3:ListBucket", "s3:ListBucketVersions"]
      }
      ] : {
      Effect    = "Allow"
      Principal = { CanonicalUser = client.id }
      Action    = client.actions
      Resource  = ["arn:aws:s3:::${yandex_storage_bucket.repo.bucket}", "arn:aws:s3:::${yandex_storage_bucket.repo.bucket}/*"]
      }], [for name, prefix in local.writers : {
      Effect    = "Allow"
      Principal = { CanonicalUser = yandex_iam_service_account.writer[name].id }
      Action    = ["s3:PutObject"]
      Resource  = ["arn:aws:s3:::${yandex_storage_bucket.repo.bucket}/${prefix}/*"]
      }], [{
      Effect    = "Deny"
      Principal = "*"
      Action    = ["s3:PutObject"]
      Resource  = ["arn:aws:s3:::${yandex_storage_bucket.repo.bucket}/*"]
      Condition = { Null = { "s3:if-none-match" = "true" } }
    }])
  })
}

resource "yandex_kms_symmetric_key_iam_binding" "writers" {
  count            = length(local.writers) > 0 ? 1 : 0
  symmetric_key_id = yandex_kms_symmetric_key.repo.id
  role             = "kms.keys.encrypter"
  members          = [for writer in yandex_iam_service_account.writer : "serviceAccount:${writer.id}"]
}

resource "yandex_iam_service_account_static_access_key" "writer" {
  for_each           = yandex_iam_service_account.writer
  service_account_id = each.value.id
}

resource "vault_kv_secret_v2" "writer" {
  for_each   = yandex_iam_service_account_static_access_key.writer
  depends_on = [yandex_storage_bucket_iam_binding.client, yandex_kms_symmetric_key_iam_binding.writers]

  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_repo_bucket/writers/${each.key}"
  data_json_wo = jsonencode({
    bucket     = yandex_storage_bucket.repo.bucket
    access_key = each.value.access_key
    secret_key = each.value.secret_key
  })
  data_json_wo_version = parseint(substr(sha256(each.value.id), 0, 12), 16)
}
